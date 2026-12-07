// S-0878: the project in every link a page draws and in the address bar, so that a reload, a link
// opened in a new tab, or a copied link stays in the project the tab was looking at. A .svelte.test
// so it runs in the client project's jsdom, which has a document, a location, and MutationObserver.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { keepProjectInUrl, projectHref, tagAll, tagLinks, urlProject } from './projectlinks';

/** Let the MutationObserver's callback, a microtask, run. */
const settle = () => new Promise<void>((r) => setTimeout(r, 0));

describe('projectHref', () => {
	const origin = 'http://dash.example';

	it('adds the project to a path, keeping the query and the hash it has', () => {
		expect(projectHref('/items/S-0001', 'harbour', origin)).toBe('/items/S-0001?project=harbour');
		expect(projectHref('/docs/a.md?x=1#Intro', 'harbour', origin)).toBe(
			'/docs/a.md?x=1&project=harbour#Intro'
		);
		expect(projectHref('/board#lane', 'a b', origin)).toBe('/board?project=a%20b#lane');
		expect(projectHref('?tab=log', 'harbour', origin)).toBe('?tab=log&project=harbour');
	});

	it('adds it to an absolute URL of this origin, which stays absolute', () => {
		expect(projectHref('http://dash.example/board?x=1', 'harbour', origin)).toBe(
			'http://dash.example/board?x=1&project=harbour'
		);
	});

	it('leaves a link naming a project of its own, and one with no project to add', () => {
		expect(projectHref('/board?project=other', 'harbour', origin)).toBe('/board?project=other');
		expect(projectHref('/board', null, origin)).toBe('/board');
		expect(projectHref('/board', undefined, origin)).toBe('/board');
	});

	it('leaves a hash on this page, another origin, and what is not http(s)', () => {
		expect(projectHref('#top', 'harbour', origin)).toBe('#top');
		expect(projectHref('', 'harbour', origin)).toBe('');
		expect(projectHref('https://github.com/x', 'harbour', origin)).toBe('https://github.com/x');
		expect(projectHref('//elsewhere.example/x', 'harbour', origin)).toBe('//elsewhere.example/x');
		expect(projectHref('mailto:a@b.example', 'harbour', origin)).toBe('mailto:a@b.example');
		expect(projectHref('blob:http://dash.example/1', 'harbour', origin)).toBe(
			'blob:http://dash.example/1'
		);
	});
});

describe('tagLinks', () => {
	let root: HTMLDivElement;
	let stop: (() => void) | undefined;
	let project: string | null;
	const href = (sel: string) => root.querySelector(sel)?.getAttribute('href');

	beforeEach(() => {
		project = 'harbour';
		root = document.createElement('div');
		document.body.append(root);
	});
	afterEach(() => {
		stop?.();
		stop = undefined;
		root.remove();
	});

	it('tags a link drawn without the project, and leaves the ones that need none', () => {
		root.innerHTML = `
			<a id="card" href="/items/S-0001">card</a>
			<a id="query" href="/docs/a.md?x=1#Intro">doc</a>
			<a id="other" href="/board?project=other">other</a>
			<a id="hash" href="#top">top</a>
			<a id="off" href="https://github.com/x">off</a>
			<a id="abs" href="${location.origin}/board">abs</a>`;
		stop = tagLinks(root, () => project);
		expect(href('#card')).toBe('/items/S-0001?project=harbour');
		expect(href('#query')).toBe('/docs/a.md?x=1&project=harbour#Intro');
		expect(href('#other')).toBe('/board?project=other');
		expect(href('#hash')).toBe('#top');
		expect(href('#off')).toBe('https://github.com/x');
		expect(href('#abs')).toBe(`${location.origin}/board?project=harbour`);
	});

	it('tags a link added after it starts, and one inside an element added', async () => {
		stop = tagLinks(root, () => project);
		const a = document.createElement('a');
		a.id = 'late';
		a.setAttribute('href', '/threads');
		const wrap = document.createElement('p');
		wrap.innerHTML = '<a id="nested" href="/inbox">inbox</a>';
		root.append(a, wrap);
		await settle();
		expect(href('#late')).toBe('/threads?project=harbour');
		expect(href('#nested')).toBe('/inbox?project=harbour');
	});

	it('tags again an href changed later, once, without looping', async () => {
		root.innerHTML = '<a id="card" href="/items/S-0001">card</a>';
		stop = tagLinks(root, () => project);
		const a = root.querySelector('#card')!;
		const set = vi.spyOn(a, 'setAttribute');
		a.setAttribute('href', '/items/S-0002');
		await settle();
		await settle();
		expect(href('#card')).toBe('/items/S-0002?project=harbour');
		// the test's own set and the tagger's, and nothing after
		expect(set).toHaveBeenCalledTimes(2);
	});

	it('adds nothing while there is no project', async () => {
		project = null;
		root.innerHTML = '<a id="card" href="/items/S-0001">card</a>';
		stop = tagLinks(root, () => project);
		root.insertAdjacentHTML('beforeend', '<a id="late" href="/threads">t</a>');
		await settle();
		expect(href('#card')).toBe('/items/S-0001');
		expect(href('#late')).toBe('/threads');
	});

	it('retags its own links for a project switched to, and not those naming their own', () => {
		root.innerHTML = `
			<a id="card" href="/items/S-0001">card</a>
			<a id="other" href="/board?project=other">other</a>`;
		stop = tagLinks(root, () => project);
		project = 'quay';
		tagAll(root, project);
		expect(href('#card')).toBe('/items/S-0001?project=quay');
		expect(href('#other')).toBe('/board?project=other');
		project = null;
		tagAll(root, project);
		expect(href('#card')).toBe('/items/S-0001');
	});

	it('stops when told to', async () => {
		stop = tagLinks(root, () => project);
		stop();
		root.insertAdjacentHTML('beforeend', '<a id="late" href="/threads">t</a>');
		await settle();
		expect(href('#late')).toBe('/threads');
	});
});

describe('keepProjectInUrl', () => {
	afterEach(() => history.replaceState(null, '', '/'));

	it('puts the project into an address that names none, keeping the rest', () => {
		history.replaceState(null, '', '/items/S-0001?tab=log#notes');
		const replace = vi.fn();
		keepProjectInUrl('harbour', replace);
		expect(replace).toHaveBeenCalledOnce();
		const url = replace.mock.calls[0][0] as URL;
		expect(url.pathname + url.search + url.hash).toBe(
			'/items/S-0001?tab=log&project=harbour#notes'
		);
	});

	it('leaves an address that names a project, and does nothing without one', () => {
		history.replaceState(null, '', '/board?project=other');
		const replace = vi.fn();
		keepProjectInUrl('harbour', replace);
		expect(urlProject()).toBe('other');
		history.replaceState(null, '', '/board');
		keepProjectInUrl(null, replace);
		expect(urlProject()).toBeNull();
		expect(replace).not.toHaveBeenCalled();
	});
});
