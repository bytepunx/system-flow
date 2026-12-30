// S-1048: IdLink draws one artifact ID as a link to where it leads, with the project the tab
// views, and a value that is no artifact ID as plain text.
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { projectState, resetForTests } from '$lib/project.svelte';
import IdLink from './IdLink.svelte';

let target: HTMLElement;
let component: ReturnType<typeof mount> | undefined;

function show(props: { id: string; label?: string; class?: string; newTab?: boolean }) {
	component = mount(IdLink, { target, props });
	flushSync();
}
const links = () => [...target.querySelectorAll<HTMLAnchorElement>('a')];
const href = () => links()[0].getAttribute('href');

beforeEach(() => {
	target = document.createElement('div');
	document.body.appendChild(target);
});
afterEach(() => {
	if (component) unmount(component);
	component = undefined;
	target.remove();
	resetForTests();
});

describe('IdLink', () => {
	it('links a story to its item page, by its ID, in the ID style', () => {
		show({ id: 'S-1048' });
		expect(links()).toHaveLength(1);
		expect(href()).toBe('/items/S-1048');
		expect(links()[0].textContent).toBe('S-1048');
		expect(links()[0].className).toContain('font-mono');
		expect(links()[0].className).toContain('underline');
		expect(target.textContent).toBe('S-1048');
	});

	it('links a thread to the threads page', () => {
		show({ id: 'TH-1595' });
		expect(href()).toBe('/threads?thread=TH-1595');
	});

	it('links an ADR to the /go resolver', () => {
		show({ id: 'ADR-0017' });
		expect(href()).toBe('/go/ADR-0017');
	});

	it('shows a label in place of the ID, leading where the ID does', () => {
		show({ id: 'S-1048', label: 'the story' });
		expect(links()[0].textContent).toBe('the story');
		expect(href()).toBe('/items/S-1048');
		expect(target.textContent).toBe('the story');
	});

	it('adds the class it is given to the link', () => {
		show({ id: 'T-4458', class: 'text-xs text-muted' });
		const cls = links()[0].classList;
		expect(cls).toContain('text-xs');
		expect(cls).toContain('text-muted');
		expect(cls).toContain('font-mono');
	});

	it('carries the project the tab views', () => {
		projectState.pick('acme', false);
		show({ id: 'S-1048' });
		expect(href()).toBe('/items/S-1048?project=acme');
	});

	it('carries the project into a query the href has', () => {
		projectState.pick('acme', false);
		show({ id: 'TH-1595' });
		expect(href()).toBe('/threads?thread=TH-1595&project=acme');
	});

	it('puts the project before the hash of a conversation', () => {
		projectState.pick('acme', false);
		show({ id: 'MS-0001' });
		expect(href()).toBe('/messages?project=acme#MS-0001');
	});

	it('draws a value that is no artifact ID as plain text, with no link', () => {
		show({ id: 'S-1048-one-module.md' });
		expect(links()).toEqual([]);
		expect(target.textContent).toBe('S-1048-one-module.md');
	});

	it('draws the label of a value that is no artifact ID as plain text, with no link', () => {
		show({ id: 'X-0001', label: 'nothing' });
		expect(links()).toEqual([]);
		expect(target.textContent).toBe('nothing');
	});

	it('opens in a new tab with newTab, and in this one without it (S-1084)', () => {
		show({ id: 'S-1048', newTab: true });
		expect(links()[0].getAttribute('target')).toBe('_blank');
		expect(links()[0].getAttribute('rel')).toBe('noopener');
		expect(href()).toBe('/items/S-1048');
		expect(target.textContent).toBe('S-1048');
		unmount(component!);
		show({ id: 'S-1048' });
		expect(links()[0].hasAttribute('target')).toBe(false);
		expect(links()[0].hasAttribute('rel')).toBe(false);
	});
});
