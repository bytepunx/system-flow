// S-0785: LogLink draws a log path as a link to the log page, by its path or a label, with the
// project the tab views; and S-1084: it opens in a new tab with newTab, and in this one without it.
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { projectState, resetForTests } from '$lib/project.svelte';
import LogLink from './LogLink.svelte';

const PATH = '~/.flai/serve/flai-serve.log';
let target: HTMLElement;
let component: ReturnType<typeof mount> | undefined;

function show(props: { path: string; label?: string; newTab?: boolean }) {
	component = mount(LogLink, { target, props });
	flushSync();
	return target.querySelector<HTMLAnchorElement>('[data-testid="log-link"]')!;
}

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

describe('LogLink', () => {
	it('links the path to the log page, with the project the tab views', () => {
		projectState.pick('acme', false);
		const link = show({ path: PATH });
		const href = new URL(link.getAttribute('href')!, 'http://x');
		expect(href.pathname).toBe('/ops/log');
		expect(href.searchParams.get('path')).toBe(PATH);
		expect(href.searchParams.get('project')).toBe('acme');
		expect(link.querySelector('code')!.textContent).toBe(PATH);
	});

	it('says a label in place of the path', () => {
		expect(show({ path: PATH, label: 'its log' }).textContent).toBe('its log');
	});

	it('opens in a new tab with newTab, and in this one without it (S-1084)', () => {
		const link = show({ path: PATH, newTab: true });
		expect(link.getAttribute('target')).toBe('_blank');
		expect(link.getAttribute('rel')).toBe('noopener');
		unmount(component!);
		const plain = show({ path: PATH });
		expect(plain.hasAttribute('target')).toBe(false);
		expect(plain.hasAttribute('rel')).toBe(false);
	});
});
