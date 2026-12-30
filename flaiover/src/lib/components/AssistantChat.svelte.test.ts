// S-0955: the Assistant page's chat: the messages in order with their authors and times, a reply
// rendered as markdown, the reply being written marked, flai's failure set apart, sending with
// Enter and a new line with Shift+Enter, the box kept when a send is not taken, Send waiting with
// the gate's reason or while a send is in flight, the empty state, and following the newest message.
// S-1083: an artifact ID in the title, the operator's message, or the gate's reason is a link.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import AssistantChat from './AssistantChat.svelte';
import { TURN_RUNS, type AssistantPermission, type Gate, type ShownMessage } from '$lib/assistant';

vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\w+)\]/g, (_, k: string) => params[k])
}));

const OPEN: Gate = { allowed: true, why: '' };
const OFF: Gate = {
	allowed: false,
	why: 'the assistant host action is off for this project: flai serve enable assistant'
};

const CONVERSATION: ShownMessage[] = [
	{ author: 'operator', text: 'Why is the board slow?\nIt hangs.', at: '2026-12-11T19:00:00Z' },
	{
		author: 'assistant',
		text: 'Six **event streams** fill the pool.\n\n<b>raw</b>',
		at: '2026-12-11T19:01:00Z'
	},
	{ author: 'flai', text: 'The turn failed: the harness exited 1.', at: '2026-12-11T19:02:00Z' }
];

const settle = async () => {
	for (let i = 0; i < 4; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const q = <T extends HTMLElement = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
const all = (id: string) => [...document.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`)];
/** The ID links within an element, each as its text and where it goes. */
const idLinks = (within: ParentNode | null) =>
	[...within!.querySelectorAll('[data-testid="id-link"]')].map((a) => [
		a.textContent,
		a.getAttribute('href')
	]);
const input = () => q<HTMLTextAreaElement>('chat-input')!;
const sendButton = () => q<HTMLButtonElement>('chat-send')!;
const type = (value: string) => {
	input().value = value;
	input().dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
};
const press = (o: KeyboardEventInit) => {
	const e = new KeyboardEvent('keydown', { key: 'Enter', bubbles: true, cancelable: true, ...o });
	input().dispatchEvent(e);
	flushSync();
	return e;
};

type Props = {
	messages: ShownMessage[];
	title: string;
	gate: Gate;
	sending?: boolean;
	allowable?: AssistantPermission[];
	onsend: (text: string, allow: string[]) => boolean | Promise<boolean>;
	empty?: string;
};

describe('AssistantChat (S-0955)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const onsend = vi.fn<(text: string, allow: string[]) => boolean | Promise<boolean>>(() => true);
	const show = (o: Partial<Props> = {}) => {
		const props = $state<Props>({
			messages: CONVERSATION,
			title: 'Board',
			gate: OPEN,
			onsend,
			...o
		});
		c = mount(AssistantChat, { target: document.body, props });
		flushSync();
		return props;
	};
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		onsend.mockReset();
		onsend.mockImplementation(() => true);
		document.body.innerHTML = '';
	});

	it('shows the messages in order with their authors and times', () => {
		show();
		expect(all('chat-author').map((a) => a.textContent)).toEqual(['You', 'Assistant', 'flai']);
		const times = all('chat-time');
		expect(times.map((t) => t.getAttribute('datetime'))).toEqual(CONVERSATION.map((m) => m.at));
		expect(times[0].textContent).toBe('2026-12-11 14:00 EST');
		expect(q('chat-title')?.textContent?.trim()).toBe('Board');
	});

	it("keeps the operator's line breaks as text", () => {
		show();
		const own = all('chat-text')[0];
		expect(own.tagName).toBe('P');
		expect(own.textContent).toBe('Why is the board slow?\nIt hangs.');
		expect(own.className).toContain('whitespace-pre-wrap');
	});

	it("renders a reply as markdown, raw HTML as text, and sets flai's failure apart", () => {
		show();
		const [, reply, failure] = all('chat-text');
		expect(reply.querySelector('strong')?.textContent).toBe('event streams');
		expect(reply.querySelector('b')).toBeNull();
		expect(reply.textContent).toContain('<b>raw</b>');
		expect(failure.getAttribute('role')).toBe('note');
		expect(failure.className).toContain('bg-danger-soft');
	});

	// S-0996: a message is not held to the reading width; a small indent on the side away from its
	// author tells the operator's from the assistant's and flai's.
	it("uses the chat's width, indenting each message only on the side away from its author", () => {
		show();
		for (const text of all('chat-text')) {
			expect(text.className).not.toContain('max-w-prose');
			expect(text.className).toMatch(/\bmax-w-(full|none)\b/);
		}
		const [own, reply, failure] = all('chat-message');
		expect(own.className).toContain('items-end');
		expect(own.className).toContain('sm:pl-12');
		expect(own.className).not.toContain('sm:pr-12');
		for (const other of [reply, failure]) {
			expect(other.className).toContain('items-start');
			expect(other.className).toContain('sm:pr-12');
			expect(other.className).not.toContain('sm:pl-12');
		}
	});

	it('marks the reply being written, and shows it grow', () => {
		const props = show({
			messages: [...CONVERSATION, { author: 'assistant', text: 'Look', at: '', provisional: true }]
		});
		const last = all('chat-message').at(-1)!;
		expect(last.dataset.provisional).toBe('true');
		expect(last.querySelector('[data-testid="chat-writing"]')?.textContent).toBe('writing…');
		expect(last.querySelector('time')).toBeNull();
		props.messages = [
			...CONVERSATION,
			{ author: 'assistant', text: 'Look at the *pool*', at: '', provisional: true }
		];
		flushSync();
		expect(all('chat-message').at(-1)!.querySelector('em')?.textContent).toBe('pool');
	});

	it('says so while it has no messages, and falls back to an untitled title', () => {
		show({ messages: [], title: '' });
		expect(q('chat-empty')?.textContent).toContain('No messages yet');
		expect(all('chat-message')).toHaveLength(0);
		expect(q('chat-title')?.textContent?.trim()).toBe('New conversation');
		unmount(c!);
		show({ messages: [], empty: 'Ask about the board.' });
		expect(q('chat-empty')?.textContent).toBe('Ask about the board.');
	});

	it('links the IDs in the title', () => {
		show({ title: 'Why is S-1083 waiting for ADR-0181?' });
		expect(q('chat-title')?.textContent?.trim()).toBe('Why is S-1083 waiting for ADR-0181?');
		expect(idLinks(q('chat-title'))).toEqual([
			['S-1083', '/items/S-1083'],
			['ADR-0181', '/go/ADR-0181']
		]);
	});

	it('leaves an ID that the title was cut inside as text', () => {
		show({ title: 'Compare S-1082 with S-108…' });
		expect(q('chat-title')?.textContent?.trim()).toBe('Compare S-1082 with S-108…');
		expect(idLinks(q('chat-title'))).toEqual([['S-1082', '/items/S-1082']]);
	});

	it('links the IDs in the operator’s message, its line breaks kept', () => {
		const asked = 'Why is T-4642 open?\n\n  See TH-1550,\nand E-0044.';
		show({ messages: [{ author: 'operator', text: asked, at: '2026-12-30T10:00:00Z' }] });
		const said = q('chat-text')!;
		expect(said.textContent?.trim()).toBe(asked);
		expect(said.classList).toContain('whitespace-pre-wrap');
		expect(idLinks(said)).toEqual([
			['T-4642', '/items/T-4642'],
			['TH-1550', '/threads?thread=TH-1550'],
			['E-0044', '/items/E-0044']
		]);
	});

	it('links the IDs in the reason nothing can be sent, and none inside a control', () => {
		show({
			title: 'About S-1083',
			gate: { allowed: false, why: 'the assistant is held by S-1084 until I-0037 is closed' }
		});
		expect(idLinks(q('chat-refused'))).toEqual([
			['S-1084', '/items/S-1084'],
			['I-0037', '/go/I-0037']
		]);
		expect(document.querySelector('button a, a a, label a, summary a')).toBeNull();
	});

	it('sends with Enter, trimmed, and clears the box once the send is taken', async () => {
		show();
		type('  How many streams?\n');
		const e = press({});
		expect(e.defaultPrevented).toBe(true);
		await settle();
		expect(onsend).toHaveBeenCalledWith('How many streams?', []);
		expect(input().value).toBe('');
	});

	it('sends with the Send button', async () => {
		show();
		type('Hello');
		sendButton().click();
		await settle();
		expect(onsend).toHaveBeenCalledWith('Hello', []);
	});

	it('keeps the box when the send is not taken', async () => {
		onsend.mockImplementation(async () => false);
		show();
		type('Hello');
		press({});
		await settle();
		expect(onsend).toHaveBeenCalledOnce();
		expect(input().value).toBe('Hello');
	});

	it('starts a new line with Shift+Enter', () => {
		show();
		type('Hello');
		const e = press({ shiftKey: true });
		expect(e.defaultPrevented).toBe(false);
		expect(onsend).not.toHaveBeenCalled();
	});

	it('sends nothing while the box is empty', () => {
		show();
		type('   ');
		expect(sendButton().disabled).toBe(true);
		press({});
		expect(onsend).not.toHaveBeenCalled();
	});

	it("waits while the gate refuses, saying the gate's reason", () => {
		show({ gate: { allowed: false, why: TURN_RUNS } });
		type('Next question');
		expect(sendButton().disabled).toBe(true);
		expect(q('chat-refused')?.textContent).toBe(TURN_RUNS);
		press({});
		expect(onsend).not.toHaveBeenCalled();
		expect(input().value).toBe('Next question');
		unmount(c!);
		show({ gate: OFF });
		expect(q('chat-refused')?.textContent).toContain('flai serve enable assistant');
	});

	it('waits while a send is in flight', async () => {
		let take: (taken: boolean) => void = () => {};
		onsend.mockImplementation(() => new Promise<boolean>((r) => (take = r)));
		show();
		type('First');
		press({});
		await settle();
		expect(sendButton().disabled).toBe(true);
		expect(sendButton().textContent).toBe('Sending…');
		press({});
		expect(onsend).toHaveBeenCalledOnce();
		take(true);
		await settle();
		expect(sendButton().textContent).toBe('Send');
		unmount(c!);
		onsend.mockImplementation(() => true);
		show({ sending: true });
		type('Second');
		expect(sendButton().disabled).toBe(true);
	});

	it('follows the newest message unless the operator scrolled up', async () => {
		const props = show();
		const list = q('chat-messages')!;
		Object.defineProperty(list, 'scrollHeight', { configurable: true, value: 900 });
		Object.defineProperty(list, 'clientHeight', { configurable: true, value: 300 });
		// jsdom has no layout, so the list keeps where it is scrolled to itself
		let top = 0;
		Object.defineProperty(list, 'scrollTop', {
			configurable: true,
			get: () => top,
			set: (v: number) => (top = v)
		});
		const more = (text: string) => {
			props.messages = [...props.messages, { author: 'assistant', text, at: '' }];
			flushSync();
		};
		more('one');
		await settle();
		expect(list.scrollTop).toBe(900);
		list.scrollTop = 100;
		list.dispatchEvent(new Event('scroll'));
		more('two');
		await settle();
		expect(list.scrollTop).toBe(100);
		props.messages = [{ author: 'operator', text: 'Another conversation', at: '' }];
		flushSync();
		await settle();
		expect(list.scrollTop).toBe(900);
	});

	describe('allowing a permission for a message (S-0970)', () => {
		const permission = (name: string): AssistantPermission => ({
			name,
			key: `roles.assistant.permissions.${name}`,
			on: false,
			meaning: `Lets the assistant ${name}.`,
			risk: `${name} may go wrong.`
		});
		const allowable = [permission('use_kluster'), permission('run_scripts')];
		const tick = (name: string) => {
			q<HTMLInputElement>(`chat-allow-${name}`)!.click();
			flushSync();
		};
		const ticked = (name: string) => q<HTMLInputElement>(`chat-allow-${name}`)!.checked;
		const summary = () => q('chat-allow-summary')!.textContent!.replace(/\s+/g, ' ').trim();

		it('offers those that are off, each with what it does and its risk, linking the settings', () => {
			show({ allowable });
			expect(summary()).toBe('Allow for this message only');
			const about = document.getElementById(
				q('chat-allow-use_kluster')!.getAttribute('aria-describedby')!
			)!;
			expect(about.textContent).toContain('Lets the assistant use_kluster.');
			expect(about.textContent).toContain('Risk: use_kluster may go wrong.');
			expect(q('chat-allow')!.querySelector('a')!.getAttribute('href')).toBe(
				'/workflow/assistant?tab=settings'
			);
		});

		it('offers nothing when all are on, or while the gate refuses', () => {
			show();
			expect(q('chat-allow')).toBeNull();
			unmount(c!);
			show({ allowable, gate: OFF });
			expect(q('chat-allow')).toBeNull();
		});

		it('sends what is ticked with this message, and starts the next with nothing ticked', async () => {
			show({ allowable });
			tick('run_scripts');
			expect(summary()).toBe('Allow for this message only: Run scripts');
			type('Run it');
			press({});
			await settle();
			expect(onsend).toHaveBeenLastCalledWith('Run it', ['run_scripts']);
			expect(ticked('run_scripts')).toBe(false);
			type('And again');
			press({});
			await settle();
			expect(onsend).toHaveBeenLastCalledWith('And again', []);
		});

		it('keeps the ticks when the send is not taken, and drops them in another conversation', async () => {
			onsend.mockImplementation(async () => false);
			const props = show({ allowable });
			tick('use_kluster');
			type('Deploy');
			press({});
			await settle();
			expect(ticked('use_kluster')).toBe(true);
			props.messages = [{ author: 'operator', text: 'Another conversation', at: '' }];
			flushSync();
			expect(ticked('use_kluster')).toBe(false);
		});

		it('says with a message what was allowed for it', () => {
			const [asked, reply] = CONVERSATION;
			show({ messages: [{ ...asked, allowed: ['use_kluster', 'run_scripts'] }, reply] });
			expect(all('chat-allowed').map((e) => e.textContent)).toEqual([
				'allowed: Use kluster, Run scripts'
			]);
		});
	});
});
