import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import WaiverAsk from './WaiverAsk.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string>) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

const settle = async () => {
	for (let i = 0; i < 6; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const waived = { criterion: 'two', reason: 'on the host', by: 'alex', at: '2026-12-15T20:00:00Z' };
const action = {
	method: 'item.criteria',
	params: { id: 'S-0007', hash: 'h1', waive: [3], reason: 'As asked on TH-0001' },
	label: 'Waive criterion 3',
	follow: { kind: 'answer' },
	confirm: 'Waive acceptance criterion 3 of S-0007?',
	host_action: '',
	enabled: true
};
const ask = {
	story: 'S-0007',
	criteria: [
		{ n: 1, text: 'one', ticked: true },
		{ n: 2, text: 'two', ticked: false, waived },
		{ n: 3, text: 'three', ticked: false },
		{ n: 0, text: 'four', ticked: false }
	],
	unsettled: [3],
	needs_reason: true,
	actions: [action]
};
const line = (n: number) =>
	document.querySelector(`[data-criterion="${n}"]`)?.textContent?.replace(/\s+/g, ' ').trim();

/** Each artifact ID drawn as a link within an element, with where it leads (S-1083). */
const idLinks = (within: ParentNode | null) =>
	[...within!.querySelectorAll('[data-testid="id-link"]')].map((a) => [
		a.textContent,
		a.getAttribute('href')
	]);

describe('WaiverAsk (S-1075)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const onWaived = vi.fn();
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		onWaived.mockReset();
		document.body.innerHTML = '';
	});
	const show = async (props: Record<string, unknown> = {}) => {
		c = mount(WaiverAsk, { target: document.body, props: { ask, onWaived, ...props } });
		await settle();
	};

	it('says what became of each criterion', async () => {
		await show();
		expect(line(1)).toBe('1. one Ticked.');
		expect(line(2)).toMatch(/^2\. two Waived by alex on .*: on the host$/);
		expect(line(3)).toBe('3. three Neither ticked nor waived.');
		expect(line(0)).toBe('four Reworded or removed since.');
		expect(document.querySelector('a')?.getAttribute('href')).toBe('/items/S-0007');
	});

	it('waives what is left with the served action, once confirmed', async () => {
		api.mockResolvedValue({ ok: true, status: 200, json: async () => ({ data: {} }) });
		await show();
		const button = [...document.querySelectorAll('button')].find(
			(b) => b.textContent?.trim() === 'Waive criterion 3'
		)!;
		button.click();
		await settle();
		expect(api).not.toHaveBeenCalled();
		document.querySelector<HTMLButtonElement>('[data-testid="action-confirm-yes"]')!.click();
		await settle();
		expect(api.mock.calls[0][0]).toBe('/api/actions');
		expect(JSON.parse(api.mock.calls[0][1].body)).toMatchObject({
			method: 'item.criteria',
			params: action.params
		});
		expect(onWaived).toHaveBeenCalledOnce();
	});

	it('keeps a refused waiving on the page, such as a story changed meanwhile', async () => {
		api.mockResolvedValue({
			ok: false,
			status: 409,
			json: async () => ({ error: 'S-0007 changed since it was read' })
		});
		await show();
		document.querySelector<HTMLButtonElement>('[data-testid="actions"] button')!.click();
		await settle();
		document.querySelector<HTMLButtonElement>('[data-testid="action-confirm-yes"]')!.click();
		await settle();
		expect(document.body.textContent).toContain('S-0007 changed since it was read');
		expect(onWaived).not.toHaveBeenCalled();
	});

	it('draws no button where nothing can be written, and links no page of its own', async () => {
		await show({ writable: false, here: true });
		expect(document.querySelector('button')).toBeNull();
		expect(document.querySelector('a')).toBeNull();
	});

	it('says why the story could not be read', async () => {
		await show({
			ask: {
				story: 'S-0007',
				criteria: [{ n: 0, text: 'two', ticked: false }],
				unsettled: [],
				needs_reason: false,
				error: 'S-0007 not found'
			}
		});
		expect(document.body.textContent).toContain('The story could not be read: S-0007 not found');
		expect(line(0)).toBe('two Its state is unknown.');
		// the read error names the story, which it links (S-1083)
		expect(idLinks(document.querySelector('p.text-danger'))).toEqual([['S-0007', '/items/S-0007']]);
	});

	it("links the IDs in a criterion's words and a waiver's reason (S-1083)", async () => {
		await show({
			ask: {
				...ask,
				criteria: [
					{
						n: 1,
						text: 'I-0042 is closed',
						ticked: false,
						waived: { ...waived, reason: 'As asked on TH-0001' }
					},
					{ n: 3, text: 'S-0009 reads it', ticked: false }
				]
			}
		});
		expect(line(1)).toMatch(/^1\. I-0042 is closed Waived by alex on .*: As asked on TH-0001$/);
		expect(idLinks(document.querySelector('[data-criterion="1"]'))).toEqual([
			['I-0042', '/go/I-0042'],
			['TH-0001', '/threads?thread=TH-0001']
		]);
		expect(line(3)).toBe('3. S-0009 reads it Neither ticked nor waived.');
		expect(idLinks(document.querySelector('[data-criterion="3"]'))).toEqual([
			['S-0009', '/items/S-0009']
		]);
		expect(document.querySelector('button a, a a, label a, summary a')).toBeNull();
	});
});
