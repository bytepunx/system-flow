// S-0942: a tab left open over a deployment of the dashboard reloads itself from the new build, and
// not while that would lose what the user has typed. The build is real, and so is SvelteKit's check
// of it; the deployment is /_app/version.json naming another build, until the page has reloaded.
import { expect, test, type Page } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

// what playwright.config.ts made for the run and gave the server
const dir = process.env.FLAIOVER_E2E_DIR ?? '';
const token = () => readFileSync(join(dir, 'token'), 'utf8').trim();

/** The notice's ten seconds (NOTICE_MS in src/lib/reload.svelte.ts), and a margin. */
const NOTICE_MS = 10000;
const RELOADED_MS = NOTICE_MS + 10000;

const notice = (page: Page) => page.locator('[data-deployment-notice]');
/** Whether the page is still the one marked, not one loaded since. */
const marked = (page: Page) => page.evaluate(() => 'markedByTest' in window);

/** A signed-in tab on a page, with a way to deploy another build under it. */
async function open(page: Page, baseURL: string) {
	await page.context().addCookies([{ name: 'flaiover_session', value: token(), url: baseURL }]);
	const shell = await page.goto('/license');
	await expect(page.locator('[data-top-pills]')).toBeVisible();
	await page.evaluate(() => Object.assign(window, { markedByTest: true }));
	let deployed = false;
	await page.route('**/_app/version.json', (route) =>
		deployed ? route.fulfill({ json: { version: 'another-build' } }) : route.continue()
	);
	// the page a reload loads is the new build
	page.on('domcontentloaded', () => {
		deployed = false;
	});
	const deploy = async () => {
		deployed = true;
		// returning to the window is one of the times a tab asks
		await page.evaluate(() => window.dispatchEvent(new Event('focus')));
		await expect(notice(page)).toBeVisible();
	};
	return { shell, deploy };
}

test('an open tab says another build is deployed and reloads from it by itself', async ({
	page,
	baseURL
}) => {
	test.setTimeout(60000);
	const { shell, deploy } = await open(page, baseURL!);
	expect(shell?.headers()['cache-control']).toBe('no-cache');
	await expect(notice(page)).toHaveCount(0);

	await deploy();
	await expect(notice(page)).toContainText('reloads in a moment');
	await expect.poll(() => marked(page).catch(() => true), { timeout: RELOADED_MS }).toBe(false);
	await expect(page.locator('[data-top-pills]')).toBeVisible();
	await expect(notice(page)).toHaveCount(0);
});

test('a tab reloads at the end of its next navigation, on the page navigated to', async ({
	page,
	baseURL
}) => {
	const { deploy } = await open(page, baseURL!);
	await deploy();
	await page.locator('[data-top-name]').click();
	await expect.poll(() => marked(page).catch(() => true), { timeout: NOTICE_MS / 2 }).toBe(false);
	expect(new URL(page.url()).pathname).toBe('/');
});

test('a tab does not reload over what the user has typed', async ({ page, baseURL }) => {
	test.setTimeout(90000);
	const { deploy } = await open(page, baseURL!);
	await page.evaluate(() => {
		const field = document.createElement('textarea');
		field.id = 'reply';
		document.querySelector('main')!.append(field);
	});
	await page.locator('#reply').fill('half a reply');

	await deploy();
	await expect(notice(page)).toContainText('unsaved input');
	await page.waitForTimeout(NOTICE_MS + 2000);
	expect(await marked(page)).toBe(true);
	await expect(page.locator('#reply')).toHaveValue('half a reply');

	await page.locator('#reply').fill('');
	await expect.poll(() => marked(page).catch(() => true), { timeout: RELOADED_MS }).toBe(false);
});
