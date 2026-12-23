// S-1022: a block of the Template upgrade page's file view folds open while open and closed once
// settled, gold; open, it shows the three versions it came from and the merger's note, the actions
// its kind offers, disabled while the host action is off or a write runs, and, behind Discuss, its
// conversation with the merger and a box to add to it. The page owns the writes, through onaction.
// S-1028: it names the merge's sides as its sides prop does, a template upgrade's by default.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import {
	CLASS_LOOK,
	STORY_SIDES,
	TEMPLATE_SIDES,
	type BlockKind,
	type UpgradeBlock as Block
} from '$lib/upgrade';
import { localTime } from '$lib/localtime';
import UpgradeBlock from './UpgradeBlock.svelte';

type BlockOver = Partial<Block> & Pick<Block, 'id' | 'kind'>;

const block = (over: BlockOver): Block => ({
	after: 0,
	base: [],
	template: [],
	project: [],
	hash: `h${over.id}`,
	decision: 'open',
	conversation: [],
	...over
});

const CONFLICT = block({
	id: 1,
	kind: 'conflict',
	base: ['Branch per task.'],
	template: ['Branch per story.', 'Rebase before merge.'],
	project: ['Branch per feature.'],
	note: 'Both sides renamed the branch.'
});

const TALK = [
	{ author: 'alex', at: '2026-12-20T09:00:00Z', text: 'Why drop the feature branch?' },
	{ author: 'merger', at: '2026-12-20T09:01:30Z', text: 'The new template names it per story.' }
];

const root = () => document.querySelector<HTMLElement>('[data-testid="upgrade-block"]')!;
const toggle = () => root().querySelector<HTMLButtonElement>('[data-toggle]')!;
const body = () => root().querySelector<HTMLElement>('[data-body]')!;
const talk = () => root().querySelector<HTMLElement>('[data-talk]')!;
const action = (a: string) => root().querySelector<HTMLButtonElement>(`[data-action="${a}"]`)!;
const send = () => root().querySelector<HTMLButtonElement>('[data-talk-send]')!;
const draft = () => root().querySelector<HTMLTextAreaElement>('[data-talk-draft]')!;
const said = (what: string) => root().querySelector(what)?.textContent?.trim();

/** Each action button's words and whether it is disabled, in the order shown. */
const buttons = () =>
	[...root().querySelectorAll<HTMLButtonElement>('[data-action]')].map((b) => ({
		action: b.dataset.action,
		label: b.textContent!.trim(),
		disabled: b.disabled
	}));

const type = (text: string) => {
	draft().value = text;
	draft().dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
};

// Lets onaction's promise settle and the component follow it.
const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};

describe('UpgradeBlock (S-1022)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let props: Record<string, unknown> = {};
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		document.body.innerHTML = '';
	});
	const show = (p: Record<string, unknown>) => {
		if (c) unmount(c);
		const live = $state({ onaction: vi.fn(async () => {}), ...p });
		props = live;
		c = mount(UpgradeBlock, { target: document.body, props: props as never });
		flushSync();
	};

	it.each<[BlockKind, string, string, string]>([
		['conflict', 'Conflict: both sides changed this section', 'Approve merge', 'merge'],
		['project-dropped', "The project's lines the merge dropped", 'Approve erasure', 'erasure'],
		['template-dropped', "The new template's lines the merge dropped", 'Approve erasure', 'erasure']
	])('shows an open %s with its colour, label, and actions', (kind, title, approve, kept) => {
		show({ block: block({ id: 2, kind }) });
		const look = CLASS_LOOK[kind];
		expect(root().dataset.class).toBe(kind);
		expect(root().classList.contains(look.border)).toBe(true);
		expect(toggle().classList.contains(look.text)).toBe(true);
		const icon = toggle().querySelector<HTMLElement>('[role="img"]')!;
		expect(icon.dataset.icon).toBe(kind);
		expect(icon.getAttribute('aria-label')).toBe(TEMPLATE_SIDES.classes[kind]);
		expect(said('[data-number]')).toBe('Block 2');
		expect(said('[data-kind-title]')).toBe(title);
		expect(said('[data-decided]')).toBe('Open');
		expect(root().getAttribute('aria-label')).toBe(`Block 2: ${title}, Open`);
		expect(buttons()).toEqual([
			{ action: 'restore', label: 'Restore original', disabled: false },
			{ action: 'approve', label: approve, disabled: false },
			{ action: 'say', label: 'Discuss', disabled: false }
		]);
		expect(action('approve').title).toContain(`accepting the ${kept}`);
		expect(action('restore').title).toMatch(/^Put .* lines back in the file/);
		expect(root().querySelector('[data-off]')).toBeNull();
	});

	it('shows the base, template, and project text, labelled and monospaced, and the note', () => {
		show({ block: CONFLICT });
		expect(toggle().getAttribute('aria-expanded')).toBe('true');
		expect(toggle().getAttribute('aria-controls')).toBe(body().id);
		expect(body().hidden).toBe(false);
		const versions = [...root().querySelectorAll<HTMLElement>('[data-version]')].map((v) => {
			const text = v.querySelector<HTMLElement>('[data-version-text]')!;
			const lines = [...text.querySelectorAll('[data-version-line]')];
			return {
				key: v.dataset.version,
				label: v.querySelector('[data-version-label]')!.textContent,
				lines: lines.map((l) => l.textContent),
				mono: text.classList.contains('font-mono')
			};
		});
		expect(versions).toEqual([
			{ key: 'base', label: 'Base, as the template was', lines: ['Branch per task.'], mono: true },
			{
				key: 'template',
				label: "The new template's",
				lines: ['Branch per story.', 'Rebase before merge.'],
				mono: true
			},
			{ key: 'project', label: "The project's", lines: ['Branch per feature.'], mono: true }
		]);
		expect(said('[data-note]')).toBe('Both sides renamed the branch.');
	});

	it('says none for an empty side and shows no note when there is none', () => {
		show({ block: block({ id: 3, kind: 'template-dropped', template: ['Push tags.'] }) });
		const none = [...root().querySelectorAll<HTMLElement>('[data-version-none]')];
		expect(none.map((n) => n.closest<HTMLElement>('[data-version]')!.dataset.version)).toEqual([
			'base',
			'project'
		]);
		expect(none.every((n) => n.textContent === 'none')).toBe(true);
		expect(root().querySelector('[data-note]')).toBeNull();
	});

	it('calls onaction with each action and says so on the button while it runs', async () => {
		let done!: () => void;
		const onaction = vi.fn(() => new Promise<void>((r) => (done = r)));
		show({ block: CONFLICT, onaction });
		action('restore').click();
		flushSync();
		expect(onaction).toHaveBeenCalledWith('restore', undefined);
		expect(buttons()).toEqual([
			{ action: 'restore', label: 'Restoring…', disabled: true },
			{ action: 'approve', label: 'Approve merge', disabled: true },
			{ action: 'say', label: 'Discuss', disabled: false }
		]);
		done();
		await settle();
		expect(action('restore').disabled).toBe(false);
		expect(action('restore').textContent!.trim()).toBe('Restore original');

		action('approve').click();
		flushSync();
		expect(onaction).toHaveBeenLastCalledWith('approve', undefined);
		expect(action('approve').textContent!.trim()).toBe('Approving…');
		done();
		await settle();
		expect(action('approve').textContent!.trim()).toBe('Approve merge');
	});

	it('disables every write while the page runs one', () => {
		show({ block: CONFLICT, busy: true });
		expect(action('restore').disabled).toBe(true);
		expect(action('approve').disabled).toBe(true);
		action('say').click();
		flushSync();
		type('A question.');
		expect(send().disabled).toBe(true);
	});

	it('disables every write while the host action is off, naming it and the Features page', () => {
		show({ block: CONFLICT, hostActionOn: false, hostAction: 'upgrade-writes' });
		expect(action('restore').disabled).toBe(true);
		expect(action('approve').disabled).toBe(true);
		const off = root().querySelector<HTMLElement>('[data-off]')!;
		expect(off.getAttribute('role')).toBe('status');
		expect(off.querySelector('code')!.textContent).toBe('upgrade-writes');
		expect(off.textContent).toMatch(/host action is off/);
		expect(off.querySelector('a')!.getAttribute('href')).toMatch(/\/settings\/features$/);
		action('say').click();
		flushSync();
		type('A question.');
		expect(send().disabled).toBe(true);

		show({ block: CONFLICT, hostActionOn: false });
		expect(said('[data-off] code')).toBe('template-upgrade');
	});

	it('shows what onaction throws, word for word, and clears it on the next write', async () => {
		const refusal = 'block 1 of design/conventions/git.md: no session is open; start one first';
		const onaction = vi.fn(async (): Promise<void> => {
			throw new Error(refusal);
		});
		show({ block: CONFLICT, onaction });
		action('approve').click();
		await settle();
		const error = root().querySelector<HTMLElement>('[data-error]')!;
		expect(error.getAttribute('role')).toBe('alert');
		expect(error.textContent).toBe(refusal);
		expect(action('approve').disabled).toBe(false);

		onaction.mockImplementation(async () => {});
		action('restore').click();
		await settle();
		expect(root().querySelector('[data-error]')).toBeNull();
	});

	it('opens the conversation on Discuss and sends a message, clearing the box', async () => {
		const onaction = vi.fn(async () => {});
		show({ block: CONFLICT, onaction });
		expect(action('say').getAttribute('aria-expanded')).toBe('false');
		expect(action('say').getAttribute('aria-controls')).toBe(talk().id);
		expect(talk().hidden).toBe(true);
		action('say').click();
		flushSync();
		expect(action('say').getAttribute('aria-expanded')).toBe('true');
		expect(talk().hidden).toBe(false);
		expect(said('[data-talk-empty]')).toBe('Nothing has been said about this block yet.');
		const label = root().querySelector<HTMLLabelElement>(`label[for="${draft().id}"]`)!;
		expect(label.textContent).toBe('Your message to the merger');

		expect(send().disabled).toBe(true);
		type('   ');
		expect(send().disabled).toBe(true);
		type('Keep the feature branch.');
		expect(send().disabled).toBe(false);
		send().click();
		flushSync();
		expect(onaction).toHaveBeenCalledWith('say', 'Keep the feature branch.');
		await settle();
		expect(draft().value).toBe('');
		expect(send().disabled).toBe(true);

		action('say').click();
		flushSync();
		expect(talk().hidden).toBe(true);
	});

	it('keeps the message in the box when sending fails, and says Sending… meanwhile', async () => {
		let fail!: (e: Error) => void;
		const onaction = vi.fn(() => new Promise<void>((_, r) => (fail = r)));
		show({ block: CONFLICT, onaction });
		action('say').click();
		flushSync();
		type('Keep it.');
		send().click();
		flushSync();
		expect(send().textContent!.trim()).toBe('Sending…');
		expect(send().disabled).toBe(true);
		expect(action('restore').disabled).toBe(true);
		fail(new Error('the merger is not running'));
		await settle();
		expect(draft().value).toBe('Keep it.');
		expect(said('[data-error]')).toBe('the merger is not running');
	});

	it('shows a conversation at once, oldest first, and a reply when the block comes again', () => {
		show({ block: { ...CONFLICT, conversation: TALK.slice(0, 1) } });
		expect(talk().hidden).toBe(false);
		expect(action('say').getAttribute('aria-expanded')).toBe('true');
		const messages = () =>
			[...root().querySelectorAll<HTMLElement>('[data-message]')].map((m) => [
				m.querySelector('[data-message-author]')!.textContent,
				m.querySelector('[data-message-at]')!.textContent,
				m.querySelector('[data-message-text]')!.textContent
			]);
		expect(messages()).toEqual([['alex', localTime(TALK[0].at), TALK[0].text]]);
		expect(root().querySelector('[data-message-at]')!.getAttribute('datetime')).toBe(TALK[0].at);

		props.block = { ...CONFLICT, conversation: TALK };
		flushSync();
		expect(messages()).toEqual([
			['alex', localTime(TALK[0].at), TALK[0].text],
			['merger', localTime(TALK[1].at), TALK[1].text]
		]);
	});

	it('folds a settled block closed in gold with its decision, and opens it on toggle', () => {
		show({ block: { ...CONFLICT, decision: 'approved', by: 'alex' } });
		expect(root().dataset.class).toBe('settled');
		expect(root().dataset.kind).toBe('conflict');
		expect(root().classList.contains(CLASS_LOOK.settled.border)).toBe(true);
		expect(toggle().classList.contains(CLASS_LOOK.settled.text)).toBe(true);
		expect(toggle().querySelector('[role="img"]')!.getAttribute('aria-label')).toBe(
			'In a block that has a decision'
		);
		expect(said('[data-decided]')).toBe('Approved by alex');
		expect(toggle().getAttribute('aria-expanded')).toBe('false');
		expect(body().hidden).toBe(true);
		toggle().click();
		flushSync();
		expect(toggle().getAttribute('aria-expanded')).toBe('true');
		expect(body().hidden).toBe(false);
		expect(buttons().map((b) => b.label)).toEqual(['Restore original', 'Approve merge', 'Discuss']);
	});

	it('folds closed on going from open to settled, then keeps the operator’s fold', () => {
		show({ block: CONFLICT });
		toggle().click();
		flushSync();
		expect(body().hidden).toBe(true);
		toggle().click();
		flushSync();
		expect(body().hidden).toBe(false);

		props.block = { ...CONFLICT, decision: 'restored', by: 'alex' };
		flushSync();
		expect(body().hidden).toBe(true);
		expect(said('[data-decided]')).toBe('Restored by alex');

		toggle().click();
		flushSync();
		props.block = { ...CONFLICT, decision: 'approved', by: 'alex' };
		flushSync();
		expect(body().hidden).toBe(false);
	});

	it.each<[BlockKind, string, string, string]>([
		[
			'conflict',
			'Conflict: both sides changed this section',
			'A conflict no one has settled',
			"the story's"
		],
		[
			'project-dropped',
			"The story's lines the merge dropped",
			"The story's, dropped by the merge",
			"the story's"
		],
		['template-dropped', "Main's lines the merge dropped", "Main's, dropped by the merge", "main's"]
	])("names a story's %s in its own words, same colour and icon", (kind, title, label, whose) => {
		show({ block: block({ id: 4, kind }), sides: STORY_SIDES });
		const look = CLASS_LOOK[kind];
		expect(root().classList.contains(look.border)).toBe(true);
		expect(toggle().classList.contains(look.text)).toBe(true);
		const icon = toggle().querySelector<HTMLElement>('[role="img"]')!;
		expect(icon.dataset.icon).toBe(kind);
		expect(icon.getAttribute('aria-label')).toBe(label);
		expect(icon.title).toBe(label);
		expect(said('[data-kind-title]')).toBe(title);
		expect(root().getAttribute('aria-label')).toBe(`Block 4: ${title}, Open`);
		expect(action('restore').title).toBe(`Put ${whose} lines back in the file, settling the block`);
		expect(buttons().map((b) => b.label)).toEqual([
			'Restore original',
			kind === 'conflict' ? 'Approve merge' : 'Approve erasure',
			'Discuss'
		]);
	});

	it("labels a story's three versions base, main's, and the story's", () => {
		show({ block: CONFLICT, sides: STORY_SIDES });
		const labels = [...root().querySelectorAll<HTMLElement>('[data-version]')].map((v) => [
			v.dataset.version,
			v.querySelector('[data-version-label]')!.textContent
		]);
		expect(labels).toEqual([
			['base', 'Base, as main and the story last shared it'],
			['template', "Main's"],
			['project', "The story's"]
		]);
	});
});
