// S-0785: LogText renders free text from flai with each log path in it as a LogLink to the log
// page, in the code style, keeping the project the tab views, and the rest as plain text; and
// S-1049: each artifact ID in the rest as an IdLink, while a log path or a repository path that
// holds an ID stays whole.
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { projectState, resetForTests } from '$lib/project.svelte';
import LogText from './LogText.svelte';

let target: HTMLElement;
let component: ReturnType<typeof mount> | undefined;

function show(text: string, newTab?: boolean) {
	component = mount(LogText, { target, props: { text, newTab } });
	flushSync();
}
const links = () => [...target.querySelectorAll<HTMLAnchorElement>('[data-testid="log-link"]')];
const ids = () => [...target.querySelectorAll<HTMLAnchorElement>('[data-testid="id-link"]')];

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

describe('LogText', () => {
	it('links each log path to the log page and keeps the rest as text', () => {
		const text =
			'planner started (pid 42); its output is in ~/.flai/serve/agents/planner.log on the host, and the build in `.flai-cache/kluster/logs/s-0595/build-api.log`.';
		show(text);
		expect(target.textContent).toBe(text);
		const [planner, build] = links();
		expect(links()).toHaveLength(2);
		expect(planner.textContent).toBe('~/.flai/serve/agents/planner.log');
		expect(planner.querySelector('code')!.className).toContain('font-mono');
		const href = new URL(planner.getAttribute('href')!, 'http://x');
		expect(href.pathname).toBe('/ops/log');
		expect(href.searchParams.get('path')).toBe('~/.flai/serve/agents/planner.log');
		expect(href.searchParams.has('project')).toBe(false);
		expect(new URL(build.href).searchParams.get('path')).toBe(
			'.flai-cache/kluster/logs/s-0595/build-api.log'
		);
	});

	it('keeps the project the tab views in each link', () => {
		projectState.pick('acme', false);
		show('see /tmp/a.log.');
		const href = new URL(links()[0].getAttribute('href')!, 'http://x');
		expect(href.searchParams.get('path')).toBe('/tmp/a.log');
		expect(href.searchParams.get('project')).toBe('acme');
		expect(target.textContent).toBe('see /tmp/a.log.');
	});

	it('renders text without a log path as it is', () => {
		show('the catalog is in /usr/share/catalog and the logs in /tmp/run.logs');
		expect(links()).toEqual([]);
		expect(ids()).toEqual([]);
		expect(target.textContent).toBe(
			'the catalog is in /usr/share/catalog and the logs in /tmp/run.logs'
		);
	});

	it('links a story, a thread, and an ADR it names to where each leads (S-1049)', () => {
		const text = 'S-1049 asks on TH-1595 whether ADR-0017 still holds.';
		show(text);
		expect(target.textContent).toBe(text);
		expect(ids().map((a) => [a.dataset.id, a.getAttribute('href')])).toEqual([
			['S-1049', '/items/S-1049'],
			['TH-1595', '/threads?thread=TH-1595'],
			['ADR-0017', '/go/ADR-0017']
		]);
	});

	it('keeps a log path that holds an ID one log link, and links the IDs beside it (S-1049)', () => {
		const log = '/home/op/.flai/serve/agents/planner-S-0785.log';
		const text = `planner started for S-0785; its output is in ${log} on the host`;
		show(text);
		expect(target.textContent).toBe(text);
		expect(links()).toHaveLength(1);
		expect(links()[0].dataset.path).toBe(log);
		expect(links()[0].querySelector('[data-testid="id-link"]')).toBeNull();
		expect(ids().map((a) => a.dataset.id)).toEqual(['S-0785']);
	});

	it('keeps an ID inside a repository path as text (S-1049)', () => {
		const text = 'the answer is in wip/threads/TH-1595-plan.md now';
		show(text);
		expect(ids()).toEqual([]);
		expect(target.textContent).toBe(text);
	});

	it('opens each link in a new tab with newTab, and in this one without it (S-1084)', () => {
		const text = 'S-0042 holds it: see TH-0007 and /tmp/a.log.';
		const tabs = () =>
			[...ids(), ...links()].map((a) => [a.getAttribute('target'), a.getAttribute('rel')]);
		show(text, true);
		expect(target.textContent).toBe(text);
		expect(tabs()).toEqual(Array(3).fill(['_blank', 'noopener']));
		unmount(component!);
		show(text);
		expect(tabs()).toEqual(Array(3).fill([null, null]));
	});
});
