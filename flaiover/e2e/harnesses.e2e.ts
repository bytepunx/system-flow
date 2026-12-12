// S-0948: the Harnesses page, /settings/harnesses, in Chromium. The page's own requests are
// answered in the browser by a fake host that keeps what the page wrote, as klusters.e2e.ts's does,
// so each step reads back what the step before it changed. The project has three agents and two
// harnesses: Claude Code (Default), which the story agent and the planner use, and Sandbox, a
// container harness the orchestrator uses. The operator sees each tile's used/total and the tooltip
// naming its agents; finds Delete disabled with why on both, since every agent's harness is one of
// them; adds a harness after a name the project lists is refused beside its field; clones it and
// disables the clone from the tile's menu; picks a tab, which the address keeps with the harness
// across a reload; tests it, a failed check's reason beside the field it names and its tab marked;
// and deletes the clone, which asks first. A second case has the settings host action off: the page
// names the command, offers no change, and Test still runs.
import { expect, test, type Page, type Route } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';

// what playwright.config.ts made for the run and gave the server
const dir = process.env.FLAIOVER_E2E_DIR ?? '';
const token = () => readFileSync(join(dir, 'token'), 'utf8').trim();

const DEFAULT = 'Claude Code (Default)';
const SANDBOX = 'Sandbox';
const FAST = 'Claude Code (fast)';
const COPY = 'Claude Code (fast, copy)';
const ENABLE = 'flai serve enable settings';

type Harness = {
	name: string;
	type: string;
	enabled: boolean;
	default: boolean;
	from: 'project' | 'every project' | 'default';
	program?: string;
	args?: string[];
	images?: Record<string, string>;
	used_by: string[];
};

type Agent = { key: string; harness: string; resolved: string; model: string; enabled: boolean };

/** The fake host: the project's harnesses and agents, changed by the page's writes. */
function host(settingsOn = true) {
	const s = {
		harnesses: [
			{
				name: DEFAULT,
				type: 'claude-code',
				enabled: true,
				default: true,
				from: 'default',
				program: 'claude',
				args: ['--permission-mode', 'acceptEdits'],
				used_by: ['agent', 'planning.agent']
			},
			{
				name: SANDBOX,
				type: 'container',
				enabled: true,
				default: false,
				from: 'project',
				images: { 'claude-code': 'ghcr.io/example/claude:1' },
				used_by: ['orchestration.agent']
			}
		] as Harness[],
		agents: [
			{ key: 'agent', harness: '', resolved: DEFAULT, model: '', enabled: true },
			{ key: 'planning.agent', harness: DEFAULT, resolved: DEFAULT, model: '', enabled: true },
			{ key: 'orchestration.agent', harness: SANDBOX, resolved: SANDBOX, model: '', enabled: true }
		] as Agent[],
		sent: [] as Record<string, unknown>[]
	};
	const view = () => ({
		here: settingsOn,
		everywhere: false,
		enable: ENABLE,
		enable_everywhere: `${ENABLE} --all-projects`,
		host: {
			actions: [
				{ name: 'settings', means: 'change settings', here: settingsOn, everywhere: false }
			],
			default_agent: { harness: DEFAULT, model: '' },
			agent: {
				name: 'agent',
				command: [],
				harnesses: {},
				named_harnesses: s.harnesses,
				agents: s.agents,
				agents_count: s.agents.length
			},
			checks: { commands: [], timeout_minutes: 0 },
			import_roots: []
		}
	});
	const find = (name: unknown) => s.harnesses.find((h) => h.name === name);

	async function answer(route: Route) {
		const req = route.request();
		const at = new URL(req.url()).pathname;
		const method = req.method();
		const json = (b: unknown, code = 200) => route.fulfill({ status: code, json: b });
		if (at !== '/api/settings') return route.fallback();
		if (method === 'GET') return json(view());
		const body = req.postDataJSON() as Record<string, unknown>;
		s.sent.push(body);
		if (body.kind === 'harness_test') {
			const h = find(body.name)!;
			return json({
				harness: h.name,
				type: h.type,
				passed: false,
				checks: [
					{ name: 'program', state: 'passed', detail: 'claude 2.1.0 at /usr/local/bin/claude' },
					{
						name: 'base_url',
						state: 'failed',
						detail: 'http://127.0.0.1:4000 does not answer',
						fix: 'start the proxy, or empty the base URL'
					}
				],
				warnings: []
			});
		}
		if (body.kind !== 'harness') return json({ error: 'not in this test' }, 400);
		// as on the host, a change needs the settings action
		if (!settingsOn) return json({ error: 'the settings action is off', enable: ENABLE }, 403);
		const h = find(body.name);
		if (body.add) {
			s.harnesses.push({
				name: body.name as string,
				type: body.type as string,
				enabled: true,
				default: false,
				from: 'project',
				used_by: []
			});
		} else if (!h) {
			return json({ error: `${body.name} is not a harness to set` }, 400);
		} else if (typeof body.clone === 'string') {
			s.harnesses.push({ ...structuredClone(h), name: body.clone, from: 'project', used_by: [] });
		} else if (typeof body.enabled === 'boolean') {
			h.enabled = body.enabled;
		} else if (body.remove) {
			s.harnesses = s.harnesses.filter((x) => x !== h);
		}
		return json({ harness: body.name, warnings: [] });
	}
	return { s, answer };
}

const id = (page: Page, testid: string) => page.getByTestId(testid);
const tile = (page: Page, name: string) =>
	page.locator(`[data-testid="harness-tile"][data-harness="${name}"]`);
const count = (page: Page, name: string) => tile(page, name).getByTestId('harness-tile-count');
const state = (page: Page, name: string) => tile(page, name).getByTestId('harness-tile-state');
const menu = (page: Page) => id(page, 'harness-menu');
const entry = (page: Page, action: string) => menu(page).locator(`[data-action="${action}"]`);
const param = (page: Page, key: string) => new URL(page.url()).searchParams.get(key);

/** The tile's menu, opened with a right click as on a desktop. */
async function openMenu(page: Page, name: string) {
	await tile(page, name).click({ button: 'right' });
	await expect(menu(page)).toBeVisible();
	await expect(menu(page)).toHaveAttribute('aria-label', `${name} actions`);
}

test.use({ viewport: { width: 1280, height: 900 } });

test.beforeEach(async ({ context, baseURL }) => {
	await context.addCookies([{ name: 'flaiover_session', value: token(), url: baseURL! }]);
});

test('an operator adds, clones, disables, tests, and deletes a harness', async ({
	page,
	context
}) => {
	const { s, answer } = host();
	await context.route(/\/api\//, answer);
	await page.goto('/settings/harnesses');

	// the rail: every harness, whether it is on, and its agents as used/total with their names
	await expect(id(page, 'harness-tile')).toHaveCount(2);
	await expect(state(page, DEFAULT)).toHaveText('on');
	await expect(count(page, DEFAULT)).toHaveText('2/3');
	await expect(count(page, DEFAULT)).toHaveAttribute('title', 'Used by story agent, planner');
	await expect(count(page, SANDBOX)).toHaveText('1/3');
	await expect(tile(page, DEFAULT)).toHaveAttribute('aria-current', 'true');
	await expect(id(page, 'harnesses-gate')).toHaveCount(0);

	// Delete is disabled with why on Claude Code (Default), which the story agent uses, and on a
	// harness an agent uses
	await openMenu(page, DEFAULT);
	await expect(entry(page, 'delete')).toBeDisabled();
	await expect(entry(page, 'delete')).toContainText(
		`${DEFAULT} is every project's and is not removed: disable it instead`
	);
	await page.keyboard.press('Escape');
	await expect(menu(page)).toHaveCount(0);
	await openMenu(page, SANDBOX);
	await expect(entry(page, 'delete')).toBeDisabled();
	await expect(entry(page, 'delete')).toContainText(
		'Used by orchestrator: point each at another harness on the Agents page first'
	);
	await page.keyboard.press('Escape');

	// the tabs of a container harness, with its images shown with the command that sets them
	await tile(page, SANDBOX).click();
	await expect.poll(() => param(page, 'harness')).toBe(SANDBOX);
	await expect(id(page, 'harness-tabs-list').getByRole('tab')).toHaveText([
		'General',
		'Program',
		'Permissions',
		'Container',
		'Provider'
	]);
	await id(page, 'harness-tabs-tab-container').click();
	await expect.poll(() => param(page, 'tab')).toBe('container');
	await expect(id(page, 'harness-input-images')).toBeDisabled();
	await expect(id(page, 'harness-command-images')).toContainText(
		`flai serve agent harness "${SANDBOX}" --image <inner>=<image>`
	);

	// Add harness: a name the project lists is refused beside its field, before anything is sent
	await id(page, 'harness-add-open').click();
	await id(page, 'harness-add-name').fill(DEFAULT);
	await id(page, 'harness-add-yes').click();
	await expect(id(page, 'harness-add-refused-name')).toContainText(
		`this project lists a harness named "${DEFAULT}" already`
	);
	expect(s.sent).toHaveLength(0);
	await id(page, 'harness-add-name').fill(FAST);
	await id(page, 'harness-add-type').selectOption('claude-code');
	await id(page, 'harness-add-yes').click();
	await expect(tile(page, FAST)).toBeVisible();
	await expect(count(page, FAST)).toHaveText('0/3');
	await expect(count(page, FAST)).toHaveAttribute('title', 'No agent uses it');
	expect(s.sent.at(-1)).toEqual({ kind: 'harness', name: FAST, add: true, type: 'claude-code' });
	await expect.poll(() => param(page, 'harness')).toBe(FAST);
	// a claude-code harness has no Container tab, so the address's container tab is dropped
	await expect.poll(() => param(page, 'tab')).toBeNull();
	await expect(id(page, 'harness-pane')).toHaveAttribute('data-harness', FAST);

	// Clone, from the tile's ⋯ button, asks for the new name
	await page.locator(`[data-testid="harness-menu-button"][data-harness="${FAST}"]`).click();
	await expect(menu(page)).toBeVisible();
	await entry(page, 'clone').click();
	await id(page, 'harness-clone-name').fill(COPY);
	await id(page, 'harness-clone-yes').click();
	await expect(tile(page, COPY)).toBeVisible();
	expect(s.sent.at(-1)).toEqual({ kind: 'harness', name: FAST, clone: COPY });
	await expect.poll(() => param(page, 'harness')).toBe(COPY);
	await expect(id(page, 'harness-pane')).toHaveAttribute('data-harness', COPY);

	// Disable, from the right-click menu
	await openMenu(page, COPY);
	await expect(entry(page, 'toggle')).toHaveText('Disable');
	await entry(page, 'toggle').click();
	await expect(state(page, COPY)).toHaveText('off');
	expect(s.sent.at(-1)).toEqual({ kind: 'harness', name: COPY, enabled: false });
	await expect(id(page, 'harnesses-said')).toContainText(`disabled ${COPY}`);

	// the address keeps the harness and the tab across a reload
	await id(page, 'harness-tabs-tab-permissions').click();
	await expect.poll(() => param(page, 'tab')).toBe('permissions');
	expect(param(page, 'harness')).toBe(COPY);
	await page.reload();
	await expect(tile(page, COPY)).toHaveAttribute('aria-current', 'true');
	await expect(id(page, 'harness-tabs-tab-permissions')).toHaveAttribute('aria-selected', 'true');
	await expect(id(page, 'harness-input-guard')).toBeVisible();

	// Test: each check's outcome, a failed one's reason beside its field, its tab marked
	await id(page, 'harness-test').click();
	await expect(id(page, 'harness-checks')).toContainText('A check failed');
	await expect(id(page, 'harness-check-program')).toHaveAttribute('data-state', 'passed');
	await expect(id(page, 'harness-check-base_url')).toHaveAttribute('data-state', 'failed');
	expect(s.sent.at(-1)).toEqual({ kind: 'harness_test', name: COPY });
	await expect(id(page, 'harness-tabs-tab-provider')).toHaveText('Provider (fix)');
	await id(page, 'harness-tabs-tab-provider').click();
	await expect(id(page, 'harness-failed-base_url')).toHaveText(
		'http://127.0.0.1:4000 does not answer; start the proxy, or empty the base URL'
	);
	await expect(id(page, 'harness-input-base_url')).toHaveAttribute('aria-invalid', 'true');

	// Delete, on a harness no agent uses, asks before it removes it
	await openMenu(page, COPY);
	await expect(entry(page, 'delete')).toBeEnabled();
	await entry(page, 'delete').click();
	await expect(id(page, 'harness-delete')).toContainText(
		`Remove the harness ${COPY} from this project? Its settings are lost.`
	);
	expect(s.sent.at(-1)).toEqual({ kind: 'harness_test', name: COPY });
	await id(page, 'harness-delete-yes').click();
	await expect(tile(page, COPY)).toHaveCount(0);
	expect(s.sent.at(-1)).toEqual({ kind: 'harness', name: COPY, remove: true });
	await expect(id(page, 'harness-tile')).toHaveCount(3);
});

test('with the settings action off, the page names the command, offers no change, and Test runs', async ({
	page,
	context
}) => {
	const { s, answer } = host(false);
	await context.route(/\/api\//, answer);
	await page.goto(`/settings/harnesses?harness=${encodeURIComponent(SANDBOX)}`);

	await expect(id(page, 'harnesses-gate')).toContainText(
		'Changing a harness needs the settings host action for this project'
	);
	await expect(id(page, 'harnesses-gate').locator('code')).toHaveText(ENABLE);
	await expect(id(page, 'harness-add-open')).toBeDisabled();
	await expect(id(page, 'harness-menu-button')).toHaveCount(0);
	await expect(id(page, 'harness-input-enabled')).toBeDisabled();
	await expect(id(page, 'harness-save')).toBeDisabled();

	// a right click offers no menu of the page's
	await tile(page, SANDBOX).click({ button: 'right' });
	await expect(menu(page)).toHaveCount(0);

	await id(page, 'harness-test').click();
	await expect(id(page, 'harness-checks')).toBeVisible();
	expect(s.sent).toEqual([{ kind: 'harness_test', name: SANDBOX }]);
});
