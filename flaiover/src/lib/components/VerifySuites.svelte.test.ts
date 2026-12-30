// S-0814: the review page's verification section draws the report's tiers by suite, and names the
// suites the story's next moves need and how each stands at its head.
import { afterEach, describe, expect, it } from 'vitest';
import { flushSync, mount, unmount, type ComponentProps } from 'svelte';
import VerifySuites from './VerifySuites.svelte';
import type { VerifyRow } from '$lib/review';

const row = (name: string, over: Partial<VerifyRow> = {}): VerifyRow => ({
	name,
	tier: true,
	state: 'passed',
	label: 'passed',
	duration: '1.0s',
	findings: [],
	omitted: 0,
	...over
});

// the space after a comma between a move's suites is the row's gap, not text: read it as a space
const text = (el: Element) =>
	(el.textContent ?? '')
		.replace(/\s+/g, ' ')
		.replace(/,(?=\S)/g, ', ')
		.trim();
const all = (id: string) => [...document.querySelectorAll<HTMLElement>(`[data-testid="${id}"]`)];
const stepsIn = (el: Element) => [...el.querySelectorAll('[data-testid="verify-step"]')].map(text);

describe('VerifySuites', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		document.body.innerHTML = '';
	});
	function render(props: ComponentProps<typeof VerifySuites>) {
		c = mount(VerifySuites, { target: document.body, props });
		flushSync();
	}

	it('draws one group per suite, its state, and its tiers’ rows under it', () => {
		render({
			suites: [
				{ name: 'static', passed: true, label: 'passed', rows: [row('gofmt'), row('vet')] },
				{
					name: 'behavior',
					passed: false,
					label: 'not passed',
					rows: [
						row('go-test', {
							state: 'failed',
							label: 'failed',
							findings: [{ where: 'flai/x_test.go:3 TestX', message: 'want 1' }],
							omitted: 2
						})
					]
				}
			]
		});
		const groups = all('verify-suite');
		expect(groups.map((g) => g.dataset.suite)).toEqual(['static', 'behavior']);
		expect(groups.map((g) => text(g.querySelector('span')!))).toEqual([
			'static suite passed',
			'behavior suite not passed'
		]);
		expect(groups.map(stepsIn)).toEqual([
			['passed gofmt tier 1.0s', 'passed vet tier 1.0s'],
			['failed go-test tier 1.0s flai/x_test.go:3 TestX: want 1 … 2 more findings left out']
		]);
		expect(groups[1].querySelector('span > span:last-child')!.className).toContain('text-danger');
		expect(all('verify-need')).toEqual([]);
	});

	// S-1082
	it('links the IDs a finding’s message names, and keeps its white space', () => {
		const messages = ['S-0777 waits on TH-0777\n  want 1', 'want 1\n  got 2'];
		const findings = messages.map((message) => ({ where: 'x', message }));
		const rows = [row('go-test', { state: 'failed', label: 'failed', findings })];
		render({ suites: [{ name: '', passed: false, label: 'failed', rows }] });
		const shown = [...document.querySelectorAll('.whitespace-pre-wrap')];
		expect(shown.map((e) => e.textContent)).toEqual(messages);
		expect(
			shown.map((e) =>
				[...e.querySelectorAll<HTMLElement>('[data-testid="id-link"]')].map((a) => a.dataset.id)
			)
		).toEqual([['S-0777', 'TH-0777'], []]);
	});

	it('draws a tier the report gives no suite as its row alone, as before suites', () => {
		render({
			suites: [
				{ name: '', passed: true, label: 'passed', rows: [row('flaiover')] },
				{
					name: '',
					passed: false,
					label: 'not reached',
					rows: [row('flai', { state: 'not-reached', label: 'not reached', duration: '' })]
				}
			]
		});
		expect(all('verify-suite')).toEqual([]);
		expect(all('verify-step').map(text)).toEqual([
			'passed flaiover tier 1.0s',
			'not reached flai tier'
		]);
	});

	it('names each next move, the suites it needs, and how each stands at the head', () => {
		render({
			suites: [{ name: 'static', passed: true, label: 'passed', rows: [row('gofmt')] }],
			needs: [
				{
					to: 'testing',
					rule: 'warns until they pass',
					all: false,
					suites: [
						{ name: 'static', passed: true, label: 'passed at the head' },
						{ name: 'behavior', passed: false, label: 'passed at 0dd000000000, not the head' }
					]
				},
				{
					to: 'acceptance-review',
					rule: '',
					all: true,
					suites: [{ name: 'integration', passed: false, label: 'not run' }]
				}
			]
		});
		expect(all('verify-need').map(text)).toEqual([
			'Moving to testing needs: static passed at the head, behavior passed at 0dd000000000, not the head (warns until they pass)',
			'Moving to acceptance-review needs every suite: integration not run'
		]);
		const suites = all('verify-need-suite');
		expect(suites.map((s) => s.dataset.passed)).toEqual(['true', 'false', 'false']);
		expect(suites[0].className).toContain('text-good');
		expect(suites[1].className).toContain('text-warn');
		// the moves come before the groups
		const needs = document.querySelector('[aria-label="What the next moves need"]')!;
		const first = all('verify-suite')[0];
		expect(needs.compareDocumentPosition(first) & Node.DOCUMENT_POSITION_FOLLOWING).toBeTruthy();
	});

	it('takes the classes for its place on the page', () => {
		render({ suites: [], class: 'mt-1' });
		expect(document.querySelector('[data-testid="verify-suites"]')!.className).toBe('mt-1');
	});
});
