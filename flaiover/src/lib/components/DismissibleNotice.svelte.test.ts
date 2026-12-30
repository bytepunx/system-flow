import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import DismissibleNotice from './DismissibleNotice.svelte';

const openEditor = vi.fn();
vi.mock('$lib/editor.svelte', () => ({ openEditor: (t: unknown) => openEditor(t) }));

describe('DismissibleNotice (S-0151)', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		document.body.innerHTML = '';
	});

	it('shows its text, and a right-aligned X labelled Dismiss that calls ondismiss', () => {
		const ondismiss = vi.fn();
		c = mount(DismissibleNotice, {
			target: document.body,
			props: { text: 'S-0151 → review', ondismiss, class: 'border-good', testid: 'said' }
		});
		flushSync();
		const banner = document.querySelector<HTMLElement>('[role="status"]')!;
		expect(banner.className).toContain('border-good');
		expect(document.querySelector('[data-testid="said"]')!.textContent).toBe('S-0151 → review');
		const x = document.querySelector<HTMLButtonElement>('[data-testid="dismiss"]')!;
		expect(banner.lastElementChild).toBe(x);
		expect(x.getAttribute('aria-label')).toBe('Dismiss');
		expect(ondismiss).not.toHaveBeenCalled();
		x.click();
		expect(ondismiss).toHaveBeenCalledOnce();
	});

	it('given links, opens each file a refusal names in the editor at its line, on the story (S-0378)', () => {
		c = mount(DismissibleNotice, {
			target: document.body,
			props: {
				text: 'S-0378 cannot be accepted:\n  markdown: docs/users/flai.md:12: MD009',
				ondismiss: () => {},
				role: 'alert',
				testid: 'said',
				links: { story: 'S-0378' }
			}
		});
		flushSync();
		const said = document.querySelector('[data-testid="said"]')!;
		expect(said.textContent).toBe(
			'S-0378 cannot be accepted:\n  markdown: docs/users/flai.md:12: MD009'
		);
		const link = said.querySelector<HTMLButtonElement>('button')!;
		expect(link.textContent).toBe('docs/users/flai.md:12');
		expect(link.getAttribute('aria-label')).toBe('Edit docs/users/flai.md at line 12');
		link.click();
		expect(openEditor).toHaveBeenCalledWith({
			path: 'docs/users/flai.md',
			line: 12,
			story: 'S-0378'
		});
	});

	it('links each log path it names to the log page, beside the files it opens (S-0785)', () => {
		const log = '/home/op/.flai/serve/agents/flow-S-0378-20261003T100000Z.log';
		const text = `S-0378: agent could not be started; read ${log}, and docs/users/flai.md:12`;
		c = mount(DismissibleNotice, {
			target: document.body,
			props: { text, ondismiss: () => {}, testid: 'said', links: { story: 'S-0378' } }
		});
		flushSync();
		const said = document.querySelector('[data-testid="said"]')!;
		expect(said.textContent).toBe(text);
		const link = said.querySelector<HTMLAnchorElement>('[data-testid="log-link"]')!;
		expect(link.dataset.path).toBe(log);
		expect(new URL(link.href).pathname).toBe('/ops/log');
		expect(said.querySelector('button')!.textContent).toBe('docs/users/flai.md:12');
	});

	it('takes the alert role for a refusal', () => {
		c = mount(DismissibleNotice, {
			target: document.body,
			props: { text: 'refused: no', ondismiss: () => {}, role: 'alert' }
		});
		flushSync();
		expect(document.querySelector('[role="alert"]')!.textContent).toContain('refused: no');
	});

	it('shows a time flai names in its text in the local zone (S-0329)', () => {
		c = mount(DismissibleNotice, {
			target: document.body,
			props: {
				text: 'the planner is already running for E-0016 (pid 42, started 2026-10-03T10:00:00Z)',
				ondismiss: () => {},
				testid: 'said'
			}
		});
		flushSync();
		expect(document.querySelector('[data-testid="said"]')!.textContent).toBe(
			'the planner is already running for E-0016 (pid 42, started 2026-10-03 06:00 EDT)'
		);
	});

	const show = (props: { text: string; links?: { story: string } }) => {
		c = mount(DismissibleNotice, {
			target: document.body,
			props: { ...props, ondismiss: () => {}, testid: 'said' }
		});
		flushSync();
		return document.querySelector<HTMLElement>('[data-testid="said"]')!;
	};
	const idsIn = (el: Element) =>
		[...el.querySelectorAll<HTMLAnchorElement>('[data-testid="id-link"]')].map((a) => [
			a.dataset.id,
			a.getAttribute('href')
		]);

	it('links a story, a thread, and an ADR it names, without links (S-1049)', () => {
		const text = 'S-1049 asks on TH-1595 whether ADR-0017 still holds.';
		const said = show({ text });
		expect(said.textContent).toBe(text);
		expect(idsIn(said)).toEqual([
			['S-1049', '/items/S-1049'],
			['TH-1595', '/threads?thread=TH-1595'],
			['ADR-0017', '/go/ADR-0017']
		]);
	});

	it('links the IDs it names beside the files it opens and the logs it links, given links (S-1049)', () => {
		const log = '/home/op/.flai/serve/agents/flow-S-0378-20261003T100000Z.log';
		const text = `S-0378 cannot start: see TH-1595, ${log}, ADR-0017, and docs/users/flai.md:12`;
		const said = show({ text, links: { story: 'S-0378' } });
		expect(said.textContent).toBe(text);
		expect(idsIn(said)).toEqual([
			['S-0378', '/items/S-0378'],
			['TH-1595', '/threads?thread=TH-1595'],
			['ADR-0017', '/go/ADR-0017']
		]);
		const logs = [...said.querySelectorAll<HTMLAnchorElement>('[data-testid="log-link"]')];
		expect(logs).toHaveLength(1);
		expect(logs[0].dataset.path).toBe(log);
		expect(logs[0].querySelector('[data-testid="id-link"]')).toBeNull();
		const file = said.querySelector('button')!;
		expect(file.textContent).toBe('docs/users/flai.md:12');
		expect(file.querySelector('[data-testid="id-link"]')).toBeNull();
	});

	it('keeps an ID inside a repository path as text (S-1049)', () => {
		const text = 'the answer is in wip/threads/TH-1595-plan.md now';
		const said = show({ text });
		expect(idsIn(said)).toEqual([]);
		expect(said.textContent).toBe(text);
	});

	it('shows a time in the local zone beside an ID it links (S-1049)', () => {
		const said = show({ text: 'S-1049 was moved at 2026-10-03T10:00:00Z' });
		expect(said.textContent).toBe('S-1049 was moved at 2026-10-03 06:00 EDT');
		expect(idsIn(said)).toEqual([['S-1049', '/items/S-1049']]);
	});

	it('renders text with no ID as it is (S-1049)', () => {
		const text = 'refused: the worktree has uncommitted changes';
		const said = show({ text });
		expect(idsIn(said)).toEqual([]);
		expect(said.textContent).toBe(text);
	});
});
