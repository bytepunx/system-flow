// S-1041: the host's reminder channel on the Features page. It shows whether a webhook and a
// command are set, with the webhook's host and the command's program alone, never a value; Save
// sends only the fields typed through settings.notify; Clear asks first, then sends clear; flai's
// refusal is said in its words, or drawn by Refusal when it is for a host action; the section is
// read-only until settings is on everywhere, with Refusal and no command (S-1036); and a flai too
// old for it draws UpgradeNotice in the form's place.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { NotifyShown, SettingsView } from '$lib/settings';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

import NotifySettings from './NotifySettings.svelte';

const settle = async () => {
	for (let i = 0; i < 8; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const text = (id: string) => q(id)!.textContent!.replace(/\s+/g, ' ').trim();
const labels = () =>
	[...document.querySelectorAll('[data-testid="action-button"]')].map((b) => b.textContent!.trim());
/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const STORY = ['S-0042', '/items/S-0042', '_blank'];
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});

const NONE: NotifyShown = { url_set: false, url_host: '', command_set: false, command_program: '' };
const BOTH: NotifyShown = {
	url_set: true,
	url_host: 'https://ntfy.sh',
	command_set: true,
	command_program: 'curl'
};

function view(notify: NotifyShown | undefined, everywhere = true): SettingsView {
	return {
		here: true,
		everywhere,
		enable: 'flai serve enable settings',
		enable_everywhere: 'flai serve enable settings --all-projects',
		host: {
			actions: [],
			agent: { name: '', command: [], harnesses: {} },
			checks: { commands: [], timeout_minutes: 15 },
			import_roots: [],
			notify
		}
	};
}

type Sent = Record<string, unknown>;
/** Answers each settings write with reply, and the host read the upgrade notice makes. */
function backend(reply: [number, unknown] = [200, { ...BOTH, warnings: [] }]) {
	const sent: Sent[] = [];
	api.mockImplementation(async (url: string, init?: { method?: string; body?: string }) => {
		if (url === '/api/settings' && init?.method === 'POST') {
			sent.push(JSON.parse(init.body!) as Sent);
			return answer(...reply);
		}
		if (url === '/api/host') return answer(200, { host_enabled: true });
		return answer(404, { error: 'not here' });
	});
	return sent;
}

function type(id: string, value: string) {
	const field = q<HTMLInputElement>(id)!;
	field.value = value;
	field.dispatchEvent(new Event('input', { bubbles: true }));
}

describe('NotifySettings (S-1041)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const onsaved = vi.fn();
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		onsaved.mockReset();
		document.body.innerHTML = '';
	});
	const show = async (v: SettingsView) => {
		c = mount(NotifySettings, { target: document.body, props: { view: v, onsaved } });
		await settle();
	};

	it('says neither is set and that flai serve then only logs a reminder', async () => {
		backend();
		await show(view(NONE));
		expect(text('notify-webhook')).toBe('not set');
		expect(text('notify-command')).toBe('not set');
		expect(text('notify-none')).toContain('With neither set, flai serve only logs a reminder.');
		expect(document.body.textContent).toContain('not shown, since either may hold a secret');
		expect(q<HTMLButtonElement>('notify-clear')!.disabled).toBe(true);
	});

	it('shows the webhook by its host and the command by its program, and never a value', async () => {
		backend();
		await show(view(BOTH));
		expect(text('notify-webhook')).toBe('set, to https://ntfy.sh');
		expect(text('notify-command')).toBe('set, runs curl');
		expect(q('notify-none')).toBeNull();
		expect(q<HTMLInputElement>('notify-url')!.value).toBe('');
		expect(q<HTMLInputElement>('notify-command-field')!.value).toBe('');
		expect(document.body.textContent).toContain('sh -c');
		expect(document.body.textContent).toContain("the reminder's JSON on its standard input");
	});

	it('saves only the fields typed, empties them, and asks the page to read again', async () => {
		const sent = backend();
		await show(view(NONE));
		expect(q<HTMLButtonElement>('notify-save')!.disabled).toBe(true);
		type('notify-url', ' https://ntfy.sh/secret-topic ');
		await settle();
		q<HTMLButtonElement>('notify-save')!.click();
		await settle();
		expect(sent).toEqual([{ kind: 'notify', url: 'https://ntfy.sh/secret-topic' }]);
		expect(onsaved).toHaveBeenCalledTimes(1);
		expect(text('said-notify')).toBe('Saved the webhook.');
		expect(q('said-notify')!.getAttribute('role')).toBe('status');
		expect(q<HTMLInputElement>('notify-url')!.value).toBe('');
		expect(document.body.textContent).not.toContain('secret-topic');

		type('notify-url', 'https://a.example/hook');
		type('notify-command-field', 'curl -d @- https://b.example');
		await settle();
		q<HTMLButtonElement>('notify-save')!.click();
		await settle();
		expect(sent[1]).toEqual({
			kind: 'notify',
			url: 'https://a.example/hook',
			command: 'curl -d @- https://b.example'
		});
		expect(text('said-notify')).toBe('Saved the webhook and the command.');
	});

	it('clears the channel only once it is confirmed', async () => {
		const sent = backend([200, { ...NONE, warnings: [] }]);
		await show(view(BOTH));
		q<HTMLButtonElement>('notify-clear')!.click();
		await settle();
		expect(text('notify-confirm-clear')).toContain('Clear the reminder channel?');
		q<HTMLButtonElement>('notify-confirm-clear-no')!.click();
		await settle();
		expect(sent).toEqual([]);
		expect(q('notify-confirm-clear')).toBeNull();

		q<HTMLButtonElement>('notify-clear')!.click();
		await settle();
		q<HTMLButtonElement>('notify-confirm-clear-yes')!.click();
		await settle();
		expect(sent).toEqual([{ kind: 'notify', clear: true }]);
		expect(onsaved).toHaveBeenCalledTimes(1);
		expect(text('said-notify')).toContain('Cleared');
	});

	it("says flai's refusal in its words, keeps what was typed, and reads nothing again", async () => {
		const words =
			'url is not an absolute http or https webhook with a host: give one such as https://ntfy.sh/<topic>';
		backend([400, { error: words }]);
		await show(view(NONE));
		type('notify-url', 'ntfy.sh/x');
		await settle();
		q<HTMLButtonElement>('notify-save')!.click();
		await settle();
		expect(text('said-notify')).toBe(words);
		expect(q('said-notify')!.getAttribute('role')).toBe('alert');
		expect(q<HTMLInputElement>('notify-url')!.value).toBe('ntfy.sh/x');
		expect(onsaved).not.toHaveBeenCalled();
	});

	it('draws a refusal for a host action with the actions that resolve it', async () => {
		const turnOn = {
			method: 'settings.action',
			params: { action: 'settings', on: true, all_projects: true },
			label: 'Turn on settings',
			follow: { kind: 'answer' },
			host_action: 'settings',
			enabled: true
		};
		backend([
			403,
			{
				error:
					'the host action "settings" is not enabled for every project. On the host, run: flai serve enable settings --all-projects',
				action: 'settings',
				hostwide: true,
				actions: [turnOn]
			}
		]);
		await show(view(NONE));
		type('notify-url', 'https://ntfy.sh/t');
		await settle();
		q<HTMLButtonElement>('notify-save')!.click();
		await settle();
		expect(q('said-notify')!.querySelector('[data-testid="refusal"]')).not.toBeNull();
		expect(text('refusal-message')).toBe(
			'the host action "settings" is not enabled for every project.'
		);
		expect(labels()).toEqual(['Turn on settings']);
		expect(document.body.textContent).not.toContain('flai serve enable');
		expect(onsaved).not.toHaveBeenCalled();
	});

	it('is read-only until settings is on everywhere, saying it is turned on only in a shell', async () => {
		backend();
		await show(view(BOTH, false));
		expect(text('notify-webhook')).toBe('set, to https://ntfy.sh');
		expect(text('gate')).toContain('needs the settings host action on for every project');
		expect(q('gate')!.querySelector('[data-testid="refusal-shell-only"]')).not.toBeNull();
		expect(document.body.textContent).not.toContain('flai serve enable');
		expect(q('notify-url')).toBeNull();
		expect(q('notify-save')).toBeNull();
		expect(q('notify-clear')).toBeNull();
	});

	it('draws the upgrade notice in place of the form for a flai that sends no channel', async () => {
		backend();
		await show(view(undefined));
		expect(q('notify-upgrade')).not.toBeNull();
		expect(text('upgrade-need')).toBe('This flai cannot set the reminder channel yet.');
		expect(q('notify-url')).toBeNull();
		expect(q('notify-channel')).toBeNull();
	});

	it('draws the upgrade notice when the write answers 501, with the need it carries', async () => {
		backend([
			501,
			{
				error: 'flai 1.140.0 cannot set the reminder channel yet',
				needs_flai: { what: 'set the reminder channel', method: 'settings.notify', flai: '1.140.0' }
			}
		]);
		await show(view(NONE));
		type('notify-command-field', 'cat');
		await settle();
		q<HTMLButtonElement>('notify-save')!.click();
		await settle();
		expect(text('upgrade-need')).toBe('flai 1.140.0 cannot set the reminder channel yet.');
		expect(q('notify-save')).toBeNull();
		expect(q('said-notify')).toBeNull();
		expect(onsaved).not.toHaveBeenCalled();
	});

	it('links the IDs flai names in its answer, in a new tab, and none in a save that passed (S-1084)', async () => {
		const save = async () => {
			type('notify-url', 'https://ntfy.sh/x');
			await settle();
			q<HTMLButtonElement>('notify-save')!.click();
			await settle();
		};
		backend([409, { error: 'S-0042 is setting the channel' }]);
		await show(view(NONE));
		await save();
		expect(q('said-notify')!.textContent).toBe('S-0042 is setting the channel');
		expect(leads(q('said-notify')!)).toEqual([STORY]);
		expect(q<HTMLInputElement>('notify-url')!.value).toBe('https://ntfy.sh/x');
		api.mockRejectedValue(new Error('no answer while S-0042 deploys'));
		await save();
		expect(q('said-notify')!.textContent).toBe('no answer while S-0042 deploys');
		expect(leads(q('said-notify')!)).toEqual([STORY]);
		backend();
		await save();
		expect(q('said-notify')!.textContent).toBe('Saved the webhook.');
		expect(leads(q('said-notify')!)).toEqual([]);
	});
});
