// S-0942: what a reload the dashboard makes by itself waits for.
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { holdReload, reloadHeld, trackInput } from './reloadhold';

describe('what holds a reload back (S-0942)', () => {
	let stop = () => {};
	beforeEach(() => {
		stop = trackInput();
	});
	afterEach(() => {
		stop();
		document.body.innerHTML = '';
	});
	const field = <T extends HTMLElement>(html: string): T => {
		document.body.insertAdjacentHTML('beforeend', html);
		return document.body.querySelector<T>('[data-x]')!;
	};
	const input = (el: HTMLElement) => el.dispatchEvent(new Event('input', { bubbles: true }));
	const type = (el: HTMLInputElement | HTMLTextAreaElement, text: string) => {
		el.focus();
		el.value = text;
		input(el);
	};

	it('is nothing on a page no one typed into', () => {
		const el = field<HTMLTextAreaElement>('<textarea data-x>as read</textarea>');
		el.focus();
		expect(reloadHeld()).toBe(false);
		// filled again by the page, not the user
		el.value = 'as read again';
		expect(reloadHeld()).toBe(false);
	});

	it.each([
		['a textarea', '<textarea data-x></textarea>'],
		['a text field', '<input data-x />'],
		['a number', '<input data-x type="number" />']
	])('is what the user typed into %s, until it is sent', (_, html) => {
		const el = field<HTMLInputElement>(html);
		type(el, '12');
		expect(reloadHeld()).toBe(true);
		el.value = ''; // as a form clears what it sent
		expect(reloadHeld()).toBe(false);
	});

	it('is not a field put back as it was', () => {
		const el = field<HTMLInputElement>('<input data-x value="main" />');
		type(el, 'mainly');
		expect(reloadHeld()).toBe(true);
		type(el, 'main');
		expect(reloadHeld()).toBe(false);
	});

	it('is not a field that has left the page', () => {
		const el = field<HTMLInputElement>('<input data-x />');
		type(el, 'half a reply');
		expect(reloadHeld()).toBe(true);
		el.remove();
		expect(reloadHeld()).toBe(false);
	});

	it('is not a search', () => {
		type(field<HTMLInputElement>('<input data-x type="search" />'), 'board');
		expect(reloadHeld()).toBe(false);
	});

	it('is a choice changed in a form, not one outside, which is a filter', () => {
		const controls = [
			'<input type="checkbox" data-x />',
			'<select data-x><option>a</option><option>b</option></select>'
		];
		for (const html of controls)
			for (const inForm of [true, false]) {
				document.body.innerHTML = '';
				const el = field<HTMLElement>(inForm ? `<form>${html}</form>` : html);
				el.focus();
				if (el instanceof HTMLInputElement) el.checked = true;
				else (el as HTMLSelectElement).value = 'b';
				input(el);
				expect(reloadHeld()).toBe(inForm);
			}
	});

	it('is a toggle changed without being entered', () => {
		const el = field<HTMLInputElement>('<form><input type="checkbox" data-x /></form>');
		el.checked = true;
		input(el);
		expect(reloadHeld()).toBe(true);
		el.checked = false;
		expect(reloadHeld()).toBe(false);
	});

	it('is whatever a page says it holds, while it says so', () => {
		let dirty = false;
		const release = holdReload(() => dirty);
		expect(reloadHeld()).toBe(false);
		dirty = true;
		expect(reloadHeld()).toBe(true);
		release();
		expect(reloadHeld()).toBe(false);
	});

	it('is nothing once it stops following', () => {
		type(field<HTMLInputElement>('<input data-x />'), 'x');
		stop();
		expect(reloadHeld()).toBe(false);
	});
});
