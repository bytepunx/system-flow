// S-0170: the stop dialog says what stopping a story's agent does before it happens; S-1053: the
// thread the agent waits on links the threads page and each ID in flai's refusal links where it
// leads, while the story the dialog acts on stays text.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { AgentRun, StoryActivity } from '$lib/activity';
import AgentStopConfirm from './AgentStopConfirm.svelte';

const run: AgentRun = {
	story: 'S-0104',
	harness: 'claude-code',
	model: 'claude-haiku-4-5',
	command: 'claude',
	agent: 'agent-S-0104',
	started: '2026-09-23T18:00:00Z'
};
/** An agent that ended waiting for an answer, on the thread named, if one is. */
const asked = (thread?: string): StoryActivity => ({
	state: 'waiting',
	run: { ...run, ended: '2026-09-23T18:05:00Z', outcome: 'asked' },
	thread
});
const working: StoryActivity = { state: 'working', run: { ...run, pid: 4242 } };

const dialog = () => document.querySelector<HTMLElement>('[role="dialog"]')!;
const text = () => dialog().textContent!.replace(/\s+/g, ' ');
const idLinks = (el: Element = dialog()) =>
	[...el.querySelectorAll('[data-testid="id-link"]')].map((a) => [
		a.getAttribute('data-id'),
		a.getAttribute('href')
	]);
const alert = () => document.querySelector<HTMLElement>('[role="alert"]');

describe('AgentStopConfirm', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		document.body.innerHTML = '';
	});
	const show = (activity: StoryActivity, error: string | null = null) => {
		c = mount(AgentStopConfirm, {
			target: document.body,
			props: {
				story: 'S-0104',
				activity,
				status: 'in-progress',
				error,
				onconfirm: vi.fn(),
				oncancel: vi.fn()
			}
		});
		flushSync();
	};

	it('links the thread the agent waits on, and leaves the story it acts on as text', () => {
		show(asked('TH-0009'));
		expect(text()).toContain('It ended waiting for an answer to TH-0009. Stopped, it is not');
		expect(idLinks()).toEqual([['TH-0009', '/threads?thread=TH-0009']]);
		// the story the dialog acts on is named in its title and its warning, never as a link
		expect(document.getElementById('agent-stop-title')!.textContent).toBe("Stop S-0104's agent?");
		expect(text()).toContain('S-0104 stays in in-progress, with no agent.');
		expect(dialog().querySelector('[data-id="S-0104"]')).toBeNull();
	});

	it("links the thread from the agent's run when the activity names none", () => {
		show({ ...asked(), run: { ...asked().run, thread: 'TH-0011' } });
		expect(idLinks()).toEqual([['TH-0011', '/threads?thread=TH-0011']]);
	});

	it('names no thread, and links none, for an agent that waits without one', () => {
		show(asked());
		expect(text()).toContain('It ended waiting for an answer. Stopped, it is not');
		expect(idLinks()).toEqual([]);
	});

	it('says a working agent is ended now, with no link', () => {
		show(working);
		expect(text()).toContain('is ended now (pid 4242)');
		expect(idLinks()).toEqual([]);
	});

	it("links each ID in flai's refusal of the stop", () => {
		const refusal = 'the agent is merging S-0201 into main; TH-0009 holds why';
		show(working, refusal);
		expect(alert()!.textContent!.trim()).toBe(refusal);
		expect(idLinks(alert()!)).toEqual([
			['S-0201', '/items/S-0201'],
			['TH-0009', '/threads?thread=TH-0009']
		]);
		expect(dialog().querySelector('[data-id="S-0104"]')).toBeNull();
	});

	it('reads a refusal with no ID as it did, with no link', () => {
		const refusal = 'flai serve is not running';
		show(working, refusal);
		expect(alert()!.textContent!.trim()).toBe(refusal);
		expect(idLinks(alert()!)).toEqual([]);
	});

	it('shows no refusal before flai refuses', () => {
		show(working);
		expect(alert()).toBeNull();
	});
});
