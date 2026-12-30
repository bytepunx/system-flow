// S-1038: a story's forecast set where a chart says none is set, read for its hash and saved through
// PUT /api/items/<id>/edit as { hash, forecast }; flai's refusal, and a 422's findings, shown.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

import ForecastEdit from './ForecastEdit.svelte';

const HASH = 'b'.repeat(64);
const stories = [
	{ id: 'S-0007', title: 'Charts read the window' },
	{ id: 'S-0009', title: 'Forecasts are drawn' }
];

const settle = async () => {
	for (let i = 0; i < 5; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const json = (body: unknown, status = 200) => ({
	ok: status >= 200 && status < 300,
	status,
	statusText: status === 200 ? 'OK' : 'Refused',
	json: async () => body
});
const q = <T extends Element = HTMLElement>(id: string) =>
	document.querySelector<T>(`[data-testid="${id}"]`);
function type(id: string, value: string) {
	const el = q<HTMLInputElement>(id)!;
	el.value = value;
	el.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
}
function pick(id: string) {
	const el = q<HTMLSelectElement>('forecast-story')!;
	el.value = id;
	el.dispatchEvent(new Event('change', { bubbles: true }));
	flushSync();
}
const submit = () =>
	q('forecast-edit')!.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
/** Answers the read with the hash, and the save with what is given. */
function answer(save: ReturnType<typeof json>) {
	api.mockImplementation(async (_path: string, init?: RequestInit) =>
		init?.method === 'PUT' ? save : json({ id: 'S-0009', hash: HASH })
	);
}
/** Each artifact ID drawn as a link within an element, with where it leads (S-1083). */
const idLinks = (within: ParentNode | null) =>
	[...within!.querySelectorAll('[data-testid="id-link"]')].map((a) => [
		a.textContent,
		a.getAttribute('href')
	]);
const puts = () => api.mock.calls.filter((c) => c[1]?.method === 'PUT');

describe('ForecastEdit', () => {
	afterEach(() => {
		api.mockReset();
		document.body.innerHTML = '';
	});

	it('offers the stories given, the first picked, and sets nothing without a duration', () => {
		const c = mount(ForecastEdit, { target: document.body, props: { stories } });
		flushSync();
		const options = [...document.querySelectorAll('[data-testid="forecast-story"] option')];
		expect(options.map((o) => o.textContent)).toEqual([
			'S-0007 · Charts read the window',
			'S-0009 · Forecasts are drawn'
		]);
		expect(q<HTMLSelectElement>('forecast-story')!.value).toBe('S-0007');
		expect(q<HTMLButtonElement>('forecast-set')!.disabled).toBe(true);
		expect(q('forecast-set')!.textContent).toBe('Set forecast');
		unmount(c);
	});

	it("reads the story's hash, puts its forecast, says what it set, and calls onSaved", async () => {
		answer(json({ id: 'S-0009', changed: ['forecast'] }));
		const onSaved = vi.fn();
		const c = mount(ForecastEdit, { target: document.body, props: { stories, onSaved } });
		flushSync();
		pick('S-0009');
		type('forecast-duration', ' 6h ');
		type('forecast-delivery', '2026-10-09T17:00:00Z');
		submit();
		await settle();
		expect(api.mock.calls[0]).toEqual(['/api/items/S-0009/edit']);
		const [path, init] = puts()[0];
		expect(path).toBe('/api/items/S-0009/edit');
		expect(JSON.parse(init.body)).toEqual({
			hash: HASH,
			forecast: { duration: '6h', delivery: '2026-10-09T17:00:00Z' }
		});
		expect(onSaved).toHaveBeenCalledWith('S-0009');
		expect(q('forecast-saved')!.textContent).toBe(
			"S-0009's forecast is 6h, delivered by 2026-10-09T17:00:00Z."
		);
		expect(idLinks(q('forecast-saved'))).toEqual([['S-0009', '/items/S-0009']]);
		expect(q('forecast-error')).toBeNull();
		unmount(c);
	});

	it('leaves the delivery out when none is typed', async () => {
		answer(json({ id: 'S-0007' }));
		const c = mount(ForecastEdit, { target: document.body, props: { stories } });
		flushSync();
		type('forecast-duration', '2h');
		submit();
		await settle();
		expect(JSON.parse(puts()[0][1].body)).toEqual({ hash: HASH, forecast: { duration: '2h' } });
		expect(q('forecast-saved')!.textContent).toBe("S-0007's forecast is 2h.");
		unmount(c);
	});

	it("shows flai's refusal and does not call onSaved", async () => {
		answer(json({ error: 'forecast.duration "soon" is not a duration' }, 400));
		const onSaved = vi.fn();
		const c = mount(ForecastEdit, { target: document.body, props: { stories, onSaved } });
		flushSync();
		type('forecast-duration', 'soon');
		submit();
		await settle();
		expect(q('forecast-error')!.textContent).toContain(
			'forecast.duration "soon" is not a duration'
		);
		expect(q('forecast-saved')).toBeNull();
		expect(onSaved).not.toHaveBeenCalled();
		unmount(c);
	});

	it("shows a 422's findings and says nothing was changed", async () => {
		answer(
			json(
				{
					error: 'flai check refused the change',
					findings: [
						{
							path: 'wip/kanban/stories/S-0007.md',
							line: 4,
							level: 'error',
							rule: 'forecast.delivery',
							message: 'delivery is not a UTC time'
						}
					]
				},
				422
			)
		);
		const c = mount(ForecastEdit, { target: document.body, props: { stories } });
		flushSync();
		type('forecast-duration', '6h');
		type('forecast-delivery', 'tomorrow');
		submit();
		await settle();
		const shown = q('forecast-error')!.textContent!;
		expect(shown).toContain('flai check refused the change');
		expect(shown).toContain(
			'wip/kanban/stories/S-0007.md:4: error: forecast.delivery: delivery is not a UTC time'
		);
		expect(shown).toContain('Nothing was changed.');
		unmount(c);
	});

	it("links the IDs in the error and in a finding's message, and none in its path (S-1083)", async () => {
		answer(
			json(
				{
					error: 'S-0007 is refused',
					findings: [
						{
							path: 'wip/kanban/stories/S-0007.md',
							line: 4,
							level: 'error',
							rule: 'item.parent',
							message: 'E-0044 is cancelled'
						},
						// a path that is the ID alone stays text too: only the message links
						{ path: 'S-0009', line: 1, level: 'warn', rule: 'item.goal', message: 'no goal' }
					]
				},
				422
			)
		);
		const c = mount(ForecastEdit, { target: document.body, props: { stories } });
		flushSync();
		type('forecast-duration', '6h');
		submit();
		await settle();
		const rows = [...q('forecast-error')!.querySelectorAll('li')];
		expect(rows.map((r) => r.textContent)).toEqual([
			'wip/kanban/stories/S-0007.md:4: error: item.parent: E-0044 is cancelled',
			'S-0009:1: warn: item.goal: no goal'
		]);
		expect(idLinks(q('forecast-error')!.querySelector('p'))).toEqual([['S-0007', '/items/S-0007']]);
		expect(rows.map(idLinks)).toEqual([[['E-0044', '/items/E-0044']], []]);
		expect(document.querySelector('button a, a a, label a, summary a')).toBeNull();
		unmount(c);
	});

	it('shows why the story could not be read, and puts nothing', async () => {
		api.mockResolvedValue(json({ error: 'S-0007 not found' }, 404));
		const c = mount(ForecastEdit, { target: document.body, props: { stories } });
		flushSync();
		type('forecast-duration', '6h');
		submit();
		await settle();
		expect(q('forecast-error')!.textContent).toContain('S-0007 not found');
		expect(idLinks(q('forecast-error'))).toEqual([['S-0007', '/items/S-0007']]);
		expect(puts()).toEqual([]);
		unmount(c);
	});
});
