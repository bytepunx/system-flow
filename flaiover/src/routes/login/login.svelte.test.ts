import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';

const goto = vi.fn(async () => {});
vi.mock('$app/navigation', () => ({ goto: (...a: unknown[]) => goto(...(a as [])) }));
const page = vi.hoisted(() => ({ url: new URL('http://192.168.0.162:4242/login?next=/board') }));
vi.mock('$app/state', () => ({ page }));
vi.mock('$app/paths', () => ({ resolve: (p: string) => p }));

import Login from './+page.svelte';
import { projectState, resetForTests } from '$lib/project.svelte';

const settle = async () => {
	for (let i = 0; i < 6; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const error = () => document.querySelector('[data-testid="login-error"]')?.textContent ?? null;

async function submit(token: string) {
	const input = document.querySelector<HTMLInputElement>('input[type="password"]')!;
	input.value = token;
	input.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
	document
		.querySelector('form')!
		.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
	await settle();
}

// S-0083: a right token and a dropped cookie used to look like the page asking again, for no reason.
describe('the login page', () => {
	let c: ReturnType<typeof mount> | undefined;
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		goto.mockClear();
		vi.unstubAllGlobals();
		document.body.innerHTML = '';
		page.url = new URL('http://192.168.0.162:4242/login?next=/board');
		resetForTests();
	});
	const answers = (login: number, session: number) => {
		const fetch = vi.fn(async (url: string) => ({
			ok: (url === '/api/login' ? login : session) < 400,
			status: url === '/api/login' ? login : session
		}));
		vi.stubGlobal('fetch', fetch);
		return fetch;
	};
	const asked = (fetch: ReturnType<typeof answers>) => fetch.mock.calls.map(([url]) => url);

	it('goes on when the token is accepted and the session is kept', async () => {
		answers(200, 200);
		c = mount(Login, { target: document.body });
		await submit('the-token');
		expect(error()).toBeNull();
		expect(goto).toHaveBeenCalledWith('/board');
	});

	it('says the token was not accepted', async () => {
		answers(401, 401);
		c = mount(Login, { target: document.body });
		await submit('nope');
		expect(error()).toContain('not accepted');
		expect(goto).not.toHaveBeenCalled();
	});

	it('says so when the token is right and the browser did not keep the cookie, and stays', async () => {
		answers(200, 401);
		c = mount(Login, { target: document.body });
		await submit('the-token');
		expect(error()).toContain('The token is right');
		expect(error()).toContain('did not keep the session cookie');
		expect(goto).not.toHaveBeenCalled();
	});

	// S-0878: a link that sent its visitor to log in lands in the project it named, and the session
	// is checked against that project, not whichever one the browser picked last.
	it('goes on to next with its project and query, and asks for the session in that project', async () => {
		page.url = new URL(
			'http://192.168.0.162:4242/login?next=' +
				encodeURIComponent('/items/S-0001?thread=TH-0017&project=alpha')
		);
		projectState.pick('beta', false);
		const fetch = answers(200, 200);
		c = mount(Login, { target: document.body });
		await submit('the-token');
		expect(error()).toBeNull();
		expect(asked(fetch)).toEqual(['/api/login', '/api/agent?project=alpha']);
		expect(goto).toHaveBeenCalledWith('/items/S-0001?thread=TH-0017&project=alpha');
	});

	it("asks for the session in the tab's project when next names none", async () => {
		projectState.pick('beta', false);
		const fetch = answers(200, 200);
		c = mount(Login, { target: document.body });
		await submit('the-token');
		expect(asked(fetch)).toEqual(['/api/login', '/api/agent?project=beta']);
		expect(goto).toHaveBeenCalledWith('/board');
	});

	it('goes nowhere but this origin', async () => {
		page.url = new URL(
			'http://192.168.0.162:4242/login?next=' + encodeURIComponent('/\\evil.example')
		);
		answers(200, 200);
		c = mount(Login, { target: document.body });
		await submit('the-token');
		expect(goto).toHaveBeenCalledWith('/');
	});
});
