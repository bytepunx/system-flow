import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { localTime } from '$lib/localtime';
import CriterionWaiver from './CriterionWaiver.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

const settle = async () => {
	for (let i = 0; i < 6; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const answer = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});
const BODY = '## Acceptance criteria\n\n- [x] one\n- [ ] two\n';
const waiver = { criterion: 'two', reason: 'on the host', by: 'alex', at: '2026-12-15T20:00:00Z' };
const button = (label: string) =>
	[...document.querySelectorAll('button')].find((b) => b.textContent?.trim() === label);
const posts = () =>
	api.mock.calls
		.filter((c) => c[1]?.method === 'POST')
		.map((c) => [c[0], JSON.parse(c[1].body as string)]);

describe('CriterionWaiver (S-0969)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const onchange = vi.fn();
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		onchange.mockReset();
		document.body.innerHTML = '';
	});
	const show = (props: Record<string, unknown> = {}, body = BODY, post = answer({})) => {
		api.mockImplementation(async (_url: string, init?: { method?: string }) =>
			init?.method === 'POST' ? post : answer({ hash: 'h1', body })
		);
		c = mount(CriterionWaiver, {
			target: document.body,
			props: {
				story: 'S-0007',
				criterion: { n: 2, text: 'two' },
				writable: true,
				onchange,
				...props
			}
		});
		flushSync();
	};
	const give = (reason: string) => {
		button('Waive…')!.click();
		flushSync();
		const input = document.querySelector<HTMLInputElement>('[data-testid="waiver-reason"]')!;
		input.value = reason;
		input.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
	};

	it('waives the criterion for the reason given, on the story as it is now', async () => {
		show();
		expect(document.body.textContent).toContain('Neither ticked nor waived.');
		give('  ');
		expect(button('Waive')!.disabled).toBe(true);
		const input = document.querySelector<HTMLInputElement>('[data-testid="waiver-reason"]')!;
		input.value = ' only the host shows it ';
		input.dispatchEvent(new Event('input', { bubbles: true }));
		flushSync();
		button('Waive')!.click();
		await settle();
		expect(posts()).toEqual([
			['/api/items/S-0007/criteria', { hash: 'h1', waive: [2], reason: 'only the host shows it' }]
		]);
		expect(onchange).toHaveBeenCalledOnce();
		expect(document.querySelector('[data-testid="waiver-reason"]')).toBeNull();
	});

	it('says who waived it and why, and ends the waiver', async () => {
		show({ criterion: { n: 2, text: 'two', waiver } });
		expect(document.body.textContent).toContain('Waived by alex on');
		expect(document.body.textContent).toContain('on the host');
		button('End waiver')!.click();
		await settle();
		expect(posts()).toEqual([['/api/items/S-0007/criteria', { hash: 'h1', unwaive: [2] }]]);
	});

	// ADR-0433 §5: the delegate's waiver names the thread it was decided on
	it('links the thread a waiver was given on, and names none for one without', () => {
		const said = () =>
			document.querySelector('[data-testid="criterion-waiver"] p')!.textContent!.trim();
		const given = { ...waiver, by: 'delegate', thread: 'TH-1901' };
		show({ criterion: { n: 2, text: 'two', waiver: given } });
		expect(said()).toBe(`Waived by delegate on ${localTime(waiver.at)}, on TH-1901: on the host`);
		const links = document.querySelectorAll('a');
		expect([...links].map((a) => a.getAttribute('href'))).toEqual(['/threads?thread=TH-1901']);
		unmount(c!);
		show({ criterion: { n: 2, text: 'two', waiver } });
		expect(said()).toBe(`Waived by alex on ${localTime(waiver.at)}: on the host`);
		expect(document.querySelector('a')).toBeNull();
	});

	// S-1082: a waiver's reason and flai's refusal link the IDs they name
	it.each([
		['waits for S-0777 on TH-0777', ['S-0777', 'TH-0777']],
		['waits for nothing', []]
	])('links the IDs in the reason and in a refusal: %s', async (text, ids) => {
		const links = (selector: string) =>
			[...document.querySelectorAll<HTMLElement>(`${selector} [data-testid="id-link"]`)].map(
				(a) => a.dataset.id
			);
		show(
			{ criterion: { n: 2, text: 'two', waiver: { ...waiver, reason: text } } },
			BODY,
			answer({ error: `flai ${text}` }, 422)
		);
		expect(document.querySelector('.break-words')!.textContent).toBe(text);
		expect(links('.break-words')).toEqual(ids);
		button('End waiver')!.click();
		await settle();
		expect(document.querySelector('[role="alert"]')!.textContent).toBe(`refused: flai ${text}`);
		expect(links('[role="alert"]')).toEqual(ids);
	});

	it('sends nothing when the number names another criterion by now, and reads the story again', async () => {
		show({}, '## Acceptance criteria\n\n- [ ] new\n- [ ] one\n- [ ] two\n');
		give('r');
		button('Waive')!.click();
		await settle();
		expect(posts()).toEqual([]);
		expect(document.querySelector('[role="alert"]')!.textContent).toContain(
			'criterion 2 changed meanwhile'
		);
		expect(onchange).toHaveBeenCalledOnce();
	});

	it("shows flai's refusal and keeps the reason", async () => {
		show({}, BODY, answer({ error: 'S-0007 is archived' }, 422));
		give('r');
		button('Waive')!.click();
		await settle();
		expect(document.querySelector('[role="alert"]')!.textContent).toBe(
			'refused: S-0007 is archived'
		);
		expect(document.querySelector<HTMLInputElement>('[data-testid="waiver-reason"]')!.value).toBe(
			'r'
		);
	});

	it('sends nothing when the story cannot be read, says why, and keeps the reason', async () => {
		for (const [read, why] of [
			[async () => answer({ error: 'flai went away' }, 502), 'refused: flai went away'],
			[() => Promise.reject(new Error('no network')), 'refused: no network']
		] as const) {
			show();
			api.mockImplementation(read);
			give('r');
			button('Waive')!.click();
			await settle();
			expect(posts()).toEqual([]);
			expect(document.querySelector('[role="alert"]')!.textContent).toBe(why);
			expect(document.querySelector<HTMLInputElement>('[data-testid="waiver-reason"]')!.value).toBe(
				'r'
			);
			expect(onchange).toHaveBeenLastCalledWith(false);
			unmount(c!);
			c = undefined;
		}
	});

	it('only reads where the story cannot be written', () => {
		show({ writable: false, criterion: { n: 2, text: 'two', waiver } });
		expect(document.querySelector('button')).toBeNull();
		expect(document.body.textContent).toContain('Waived by alex');
	});
});
