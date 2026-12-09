// S-0663: DeploymentRow is one story namespace's row on the Deployments page: the story, its
// column, the namespace, the commit and whether it is the head, the last deploy and checks run
// with their outcomes, logs, and who asked, a badge per step, and the actions Deploy (or Set up
// deploys), Run checks, and Teardown once confirmed, each a callback the page runs, all disabled
// while busy. Each case of its examples file is rendered here, so the examples stay what it shows.
// S-0921 (ADR-0357 §4): the last deploy and the last checks run are each running, passed, or
// failed, in words and colour, with the board card's pulsing blue dot while it runs, and the checks
// run's log is a pane read through /api/log, followed live and open while the run runs, folded once
// it ended.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import { readFileSync } from 'node:fs';
import type { KlusterDeployment } from '$lib/server/repo';
import type { ChecksStatus } from './DeploymentRow.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

vi.mock('$app/paths', () => ({
	resolve: (route: string, params?: Record<string, string>) =>
		params ? route.replace(/\[(?:\.\.\.)?(\w+)\]/g, (_, k: string) => params[k]) : route
}));

import DeploymentRow from './DeploymentRow.svelte';
import type { Flow } from '$lib/lanes';
import { addedStateFlow, testingFlow } from '$lib/lanes.fixture';

type Props = {
	deployment: KlusterDeployment;
	flow: Flow;
	checks?: ChecksStatus;
	deployable?: boolean;
	busy?: boolean;
};
type Example = { name: string; props: Props };

const FILE =
	'../../../../design/components/flaiover/src/lib/components/DeploymentRow.examples.json';
const raw = readFileSync(new URL(FILE, import.meta.url), 'utf8');
const EXAMPLES: Example[] = JSON.parse(raw).examples;
const example = (name: string) => {
	const e = EXAMPLES.find((x) => x.name === name);
	if (!e) throw new Error(`no example named ${name} in DeploymentRow.examples.json`);
	return structuredClone(e.props);
};
const CHECKED = 'In progress, deployed at its head and checked';
const BEHIND = 'In progress, behind its head';
const FAILED = 'Its deploy failed';
const REVIEW = 'In review, its checks failed';
const AGENT = 'Asked for by its agent, while a job runs and with no deploy set up';
const CHECKING = 'Its checks run runs';

let component: ReturnType<typeof mount> | undefined;

function render(props: Record<string, unknown>) {
	const list = document.createElement('ul');
	document.body.appendChild(list);
	component = mount(DeploymentRow, { target: list, props: props as Props });
	flushSync();
}
const q = (id: string) => document.querySelector<HTMLElement>(`[data-testid="${id}"]`);
const logLink = (within: ParentNode) =>
	within.querySelector<HTMLAnchorElement>('[data-testid="log-link"]')!;
const text = (id: string) => q(id)?.textContent?.replace(/\s+/g, ' ').trim();
const buttonNamed = (label: string, within: ParentNode = document) =>
	Array.from(within.querySelectorAll('button')).find((b) => b.textContent?.trim() === label);
const steps = () => Array.from(document.querySelectorAll<HTMLAnchorElement>('a[data-step]'));
const step = (name: string) => steps().find((s) => s.dataset.step === name)!;

// what GET /api/log answers for each path the row reads, all of the log at once
let logs: Record<string, string> = {};
const reads = () =>
	api.mock.calls
		.map(([u]) => String(u))
		.filter((u) => u.startsWith('/api/log?'))
		.map((u) => new URLSearchParams(u.slice(u.indexOf('?') + 1)));
const settle = async () => {
	for (let i = 0; i < 10; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const feed = () => q('deployment-checks-log')!.querySelector<HTMLDetailsElement>('details')!;

beforeEach(() => {
	logs = {};
	api.mockReset();
	api.mockImplementation(async (url: string) => {
		const at = new URLSearchParams(url.slice(url.indexOf('?') + 1));
		const path = at.get('path')!;
		const text = logs[path] ?? '';
		return {
			ok: true,
			status: 200,
			json: async () => ({
				path,
				exists: path in logs,
				offset: 0,
				next: text.length,
				size: text.length,
				text
			})
		};
	});
});

afterEach(() => {
	if (component) unmount(component);
	component = undefined;
	document.body.innerHTML = '';
});

describe('DeploymentRow examples', () => {
	it('names every case the component is shown in', () => {
		expect(EXAMPLES.map((e) => e.name)).toEqual([CHECKED, BEHIND, FAILED, REVIEW, AGENT, CHECKING]);
	});

	it('shows a story in progress at its head and checked, with Run checks', () => {
		render(example(CHECKED));
		const link = q('deployment-who')!.querySelector('a')!;
		expect(link.textContent).toBe('S-0663');
		expect(link.getAttribute('href')).toBe('/items/S-0663');
		expect(text('deployment-who')).toContain('The Deployments page shows the namespace');
		expect(text('deployment-column')).toBe('in progress');
		expect(document.body.textContent).toContain('s-0663');
		expect(text('deployment-commit')).toBe('bb8cec4f4d2e');
		expect(text('deployment-at-head')).toBe('at its head');
		expect(q('deployment-behind')).toBeNull();
		expect(text('deployment-outcome')).toBe('passed');
		expect(text('deployment-asked-by')).toContain('asked by agent-S-0663');
		expect(text('deployment-checks-outcome')).toBe('passed');
		expect(text('deployment-checks-asked-by')).toBe('at bb8cec4f4d2e, asked by agent-S-0663');
		const log = '.flai-cache/checks/S-0663-20261113T091700Z.log';
		expect(text('deployment-checks-log')).toContain(log);
		// S-0785: the checks run's log is a link to the log page, not a path to copy
		const checks = logLink(q('deployment-checks-log')!);
		expect(checks.textContent).toBe(log);
		expect(new URL(checks.href).pathname).toBe('/ops/log');
		expect(new URL(checks.href).searchParams.get('path')).toBe(log);
		// the last deploy's log is the folder of its steps' logs: Its log opens Logs, and no
		// folder is linked as a log
		expect(q('deployment-logs')!.getAttribute('title')).toBeNull();
		expect(q('deployment-failed-log')).toBeNull();
		expect(document.querySelectorAll('[data-testid="log-link"]')).toHaveLength(1);
		// the run ended: its log's pane is folded, and read only once opened
		expect(feed().open).toBe(false);
		expect(q('deployment-checks-tail')).toBeNull();
		expect(buttonNamed('Deploy')).toBeUndefined();
		expect(buttonNamed('Run checks')).toBeDefined();
		expect(buttonNamed('Teardown')).toBeDefined();
		const badges = steps().map((s) => s.textContent);
		expect(badges).toEqual(['build · passed', 'load · passed', 'deploy · passed']);
	});

	it('shows a story behind its head with its head, Deploy, and no Run checks', () => {
		render(example(BEHIND));
		expect(text('deployment-commit')).toBe('7a4950a50c1d');
		expect(text('deployment-behind')).toBe('behind its head, ad3101cc7e8f');
		expect(q('deployment-at-head')).toBeNull();
		expect(buttonNamed('Deploy')).toBeDefined();
		expect(buttonNamed('Run checks')).toBeUndefined();
		expect(text('deployment-checks')).toBe('none since this deploy');
		expect(step('build-web').textContent).toBe('web · passed');
		expect(step('build-web').getAttribute('href')).toBe('#build');
	});

	it('shows a failed deploy with its step and error, and offers Deploy but not Run checks', () => {
		render(example(FAILED));
		expect(text('deployment-outcome')).toBe('failed, at its deploy step');
		expect(q('deployment-outcome')!.className).toContain('text-danger');
		expect(text('deployment-error')).toContain('the deploy step exited 1');
		// S-0785: the failed step's log, in its error and beside Its log, links the log page
		const log = '.flai-cache/kluster/logs/s-0586/deploy.log';
		expect(logLink(q('deployment-error')!).dataset.path).toBe(log);
		expect(text('deployment-failed-log')).toBe(`Its deploy step's log: ${log}`);
		expect(logLink(q('deployment-failed-log')!).dataset.path).toBe(log);
		expect(text('deployment-asked-by')).toContain('asked by a shell');
		expect(buttonNamed('Deploy')).toBeDefined();
		expect(buttonNamed('Run checks')).toBeUndefined();
		expect(step('deploy').dataset.outcome).toBe('failed');
		expect(step('deploy').className).toContain('bg-danger-soft');
	});

	it('shows a story in review whose checks failed, asked by flai serve', () => {
		render(example(REVIEW));
		expect(text('deployment-column')).toBe('in review');
		expect(text('deployment-asked-by')).toContain('asked by flai serve');
		expect(text('deployment-checks-outcome')).toBe('failed');
		expect(q('deployment-checks-outcome')!.className).toContain('text-danger');
		expect(text('deployment-checks-asked-by')).toContain('asked by flai serve');
		expect(feed().open).toBe(false);
		expect(buttonNamed('Run checks')).toBeDefined();
		expect(buttonNamed('Deploy')).toBeUndefined();
		// I-0448: in review flai serve runs the checks itself, so the click queues nothing
		expect(text('deployment-checks-review')).toBe(
			"In review, flai serve runs the checks itself. Run checks queues nothing: it shows the job that waits or runs, or the namespace's record."
		);
	});

	it('says nothing of review beside Run checks for a story in progress', () => {
		render(example(CHECKED));
		expect(buttonNamed('Run checks')).toBeDefined();
		expect(q('deployment-checks-review')).toBeNull();
	});

	it('shows a running deploy its agent asked for, Set up deploys, and Teardown disabled', () => {
		render(example(AGENT));
		expect(text('deployment-asked-by')).toContain('asked by agent-S-0640');
		expect(text('deployment-job')).toContain('kluster deploy runs against it');
		expect(text('deployment-outcome')).toBe('running, at its build step');
		expect(buttonNamed('Deploy')).toBeUndefined();
		expect(text('deployment-to-setup')).toBe('Set up deploys');
		expect(buttonNamed('Teardown')!.disabled).toBe(true);
		expect(step('build').dataset.outcome).toBe('running');
	});

	// S-0758: the column is named, toned, and open for a deploy by its lane's kind, not its name
	it("names the column by its lane's kind, as the Deployments page does", () => {
		const behind = example(BEHIND);
		render({ ...behind, flow: testingFlow, deployment: { ...behind.deployment, column: 'doing' } });
		expect(text('deployment-column')).toBe('in progress');
		expect(q('deployment-column')!.className).toContain('text-info');
		expect(buttonNamed('Deploy')).toBeDefined();
		unmount(component!);
		render({
			...behind,
			flow: addedStateFlow,
			deployment: { ...behind.deployment, column: 'testing' }
		});
		expect(text('deployment-column')).toBe('testing');
		expect(q('deployment-column')!.className).toContain('text-info');
		expect(buttonNamed('Deploy')).toBeDefined();
		unmount(component!);
		render({
			...behind,
			flow: addedStateFlow,
			deployment: { ...behind.deployment, column: 'done' }
		});
		expect(text('deployment-column')).toBe('done');
		expect(buttonNamed('Deploy')).toBeUndefined();
	});
});

describe('DeploymentRow actions', () => {
	it('deploys the story through onDeploy', () => {
		const onDeploy = vi.fn();
		render({ ...example(BEHIND), onDeploy });
		buttonNamed('Deploy')!.click();
		expect(onDeploy).toHaveBeenCalledWith('S-0581');
	});

	it('runs the checks through onChecks', () => {
		const onChecks = vi.fn();
		render({ ...example(CHECKED), onChecks });
		buttonNamed('Run checks')!.click();
		expect(onChecks).toHaveBeenCalledWith('S-0663');
	});

	it('tears down only once the operator confirms, and keeps it on Keep it', () => {
		const onTeardown = vi.fn();
		render({ ...example(CHECKED), onTeardown });
		expect(q('deployment-confirm-teardown')).toBeNull();
		buttonNamed('Teardown')!.click();
		flushSync();
		const confirm = q('deployment-confirm-teardown')!;
		expect(confirm.textContent).toContain("Tear down S-0663's namespace s-0663?");
		expect(buttonNamed('Teardown')!.disabled).toBe(true);
		buttonNamed('Keep it', confirm)!.click();
		flushSync();
		expect(q('deployment-confirm-teardown')).toBeNull();
		expect(onTeardown).not.toHaveBeenCalled();
		buttonNamed('Teardown')!.click();
		flushSync();
		buttonNamed('Tear it down', q('deployment-confirm-teardown')!)!.click();
		flushSync();
		expect(onTeardown).toHaveBeenCalledWith('S-0663');
		expect(q('deployment-confirm-teardown')).toBeNull();
	});

	it('opens Setup through onSetup when the block names no deploy', () => {
		const onSetup = vi.fn();
		const onDeploy = vi.fn();
		render({ ...example(FAILED), deployable: false, onSetup, onDeploy });
		expect(buttonNamed('Deploy')).toBeUndefined();
		const to = q('deployment-to-setup')!;
		expect(to.getAttribute('href')).toBe('#setup');
		to.click();
		expect(onSetup).toHaveBeenCalledOnce();
		expect(onDeploy).not.toHaveBeenCalled();
	});

	it('opens Logs at the failed step, Logs at a step, and Build at a build step', () => {
		const onLogs = vi.fn();
		const onBuild = vi.fn();
		render({ ...example(FAILED), onLogs, onBuild });
		const logs = q('deployment-logs')!;
		expect(logs.getAttribute('href')).toBe('#logs');
		logs.click();
		expect(onLogs).toHaveBeenLastCalledWith('s-0586', 'deploy');
		step('load').click();
		expect(onLogs).toHaveBeenLastCalledWith('s-0586', 'load');
		expect(step('load').getAttribute('href')).toBe('#logs');
		step('build').click();
		expect(onBuild).toHaveBeenCalledWith('s-0586', 'build');
		expect(onLogs).toHaveBeenCalledTimes(2);
	});

	it('opens Logs at the namespace when the deploy failed at no step', () => {
		const onLogs = vi.fn();
		render({ ...example(CHECKED), onLogs });
		q('deployment-logs')!.click();
		expect(onLogs).toHaveBeenCalledWith('s-0663', undefined);
	});

	it('disables Deploy, Run checks, and Teardown while busy', () => {
		const onDeploy = vi.fn();
		render({ ...example(BEHIND), busy: true, onDeploy });
		expect(buttonNamed('Deploy')!.disabled).toBe(true);
		expect(buttonNamed('Teardown')!.disabled).toBe(true);
		buttonNamed('Deploy')!.click();
		expect(onDeploy).not.toHaveBeenCalled();
		unmount(component!);
		component = undefined;
		document.body.innerHTML = '';

		render({ ...example(CHECKED), busy: true });
		expect(buttonNamed('Run checks')!.disabled).toBe(true);
		expect(buttonNamed('Teardown')!.disabled).toBe(true);
	});

	it('disables Tear it down once a job starts while the confirmation is open', () => {
		const onTeardown = vi.fn();
		const props = $state({ ...example(CHECKED), busy: false, onTeardown });
		render(props);
		buttonNamed('Teardown')!.click();
		flushSync();
		expect(buttonNamed('Tear it down')!.disabled).toBe(false);
		props.busy = true;
		flushSync();
		expect(buttonNamed('Tear it down')!.disabled).toBe(true);
		buttonNamed('Tear it down')!.click();
		expect(onTeardown).not.toHaveBeenCalled();
	});
});

// S-0921 (ADR-0357 §4): each of the last deploy and the last checks run is running, passed, or
// failed, in words and colour, with a pulsing blue dot only while it runs.
describe('DeploymentRow states', () => {
	const dot = (id: string) =>
		q(id)!.querySelector<HTMLElement>('[data-testid="agent-dot"]') ?? undefined;
	const state = (id: string) => q(id)!.dataset.state;

	it('shows a deploy and a checks run that passed in green, with no dot', () => {
		render(example(CHECKED));
		expect(state('deployment-outcome')).toBe('passed');
		expect(q('deployment-outcome')!.className).toContain('text-good-strong');
		expect(dot('deployment-outcome')).toBeUndefined();
		expect(state('deployment-checks-outcome')).toBe('passed');
		expect(q('deployment-checks-outcome')!.className).toContain('text-good-strong');
		expect(dot('deployment-checks-outcome')).toBeUndefined();
	});

	it('shows a deploy and a checks run that failed in red, with no dot', () => {
		render(example(FAILED));
		expect(state('deployment-outcome')).toBe('failed');
		expect(q('deployment-outcome')!.className).toContain('text-danger');
		expect(dot('deployment-outcome')).toBeUndefined();
		unmount(component!);
		render(example(REVIEW));
		expect(text('deployment-checks-outcome')).toBe('failed');
		expect(state('deployment-checks-outcome')).toBe('failed');
		expect(q('deployment-checks-outcome')!.className).toContain('text-danger');
		expect(dot('deployment-checks-outcome')).toBeUndefined();
	});

	it("shows a running deploy in blue, with the card's pulsing deploying dot titled with its step", () => {
		render(example(AGENT));
		expect(state('deployment-outcome')).toBe('running');
		expect(q('deployment-outcome')!.className).toContain('text-info');
		const d = dot('deployment-outcome')!;
		expect(d.dataset.indicator).toBe('deploying');
		expect(d.dataset.hue).toBe('blue');
		expect(d.className).toContain('animate-pulse');
		expect(d.getAttribute('title')).toMatch(/^deploying: build/);
	});

	it("takes a deploy kluster's lock names as running, though its record has not said so yet", () => {
		const props = example(CHECKED);
		props.deployment.job = {
			kind: 'deploy',
			story: 'S-0663',
			namespace: 's-0663',
			started_at: '2026-11-13T10:00:00Z',
			pid: 7
		};
		render(props);
		expect(text('deployment-outcome')).toBe('running');
		expect(dot('deployment-outcome')!.dataset.indicator).toBe('deploying');
		// a teardown against the namespace is no deploy
		unmount(component!);
		props.deployment.job = { ...props.deployment.job, kind: 'teardown' };
		render(props);
		expect(text('deployment-outcome')).toBe('passed');
		expect(dot('deployment-outcome')).toBeUndefined();
	});

	it("shows a running checks run in blue, with the card's pulsing checking dot titled with its check", () => {
		render(example(CHECKING));
		// the record's last run failed; the run that runs now is what the row says
		expect(text('deployment-checks-outcome')).toBe('running, at its api check');
		expect(state('deployment-checks-outcome')).toBe('running');
		expect(q('deployment-checks-outcome')!.className).toContain('text-info');
		const d = dot('deployment-checks-outcome')!;
		expect(d.dataset.indicator).toBe('checking');
		expect(d.dataset.hue).toBe('blue');
		expect(d.className).toContain('animate-pulse');
		expect(d.getAttribute('title')).toMatch(/^running checks: api/);
		expect(text('deployment-checks-asked-by')).toMatch(
			/^at fa912594e1b2, since .+, asked by agent-S-0921$/
		);
		// the deploy that passed shows no dot
		expect(dot('deployment-outcome')).toBeUndefined();
	});

	it('shows a checks run that runs though the record has none since the deploy', () => {
		const props = example(BEHIND);
		props.checks = { running: true, current: 'web', started: '2026-11-13T10:00:00Z' };
		render(props);
		expect(text('deployment-checks-outcome')).toBe('running, at its web check');
		expect(dot('deployment-checks-outcome')!.dataset.indicator).toBe('checking');
	});

	it('passes over a checks status that names another namespace, or says the run ended', () => {
		const props = example(REVIEW);
		props.checks = { running: true, current: 'api', namespace: 's-0001', started: '' };
		render(props);
		expect(text('deployment-checks-outcome')).toBe('failed');
		expect(dot('deployment-checks-outcome')).toBeUndefined();
		unmount(component!);
		props.checks = { running: false, outcome: 'passed' };
		render(props);
		expect(text('deployment-checks-outcome')).toBe('failed');
	});
});

// S-0921 (ADR-0357 §4): the checks run's log is a LogFeed read through /api/log, open and followed
// live while the run runs, folded once it ended, and the reader opens or folds it at any time.
describe('DeploymentRow checks log', () => {
	const RUNNING_LOG = '.flai-cache/checks/S-0921-20261209T102000Z.log';
	const ENDED_LOG = '.flai-cache/checks/S-0663-20261113T091700Z.log';

	it("reads the running run's log through /api/log, open and live", async () => {
		logs[RUNNING_LOG] = 'check web passed\ncheck api running\n';
		render(example(CHECKING));
		await settle();
		expect(feed().open).toBe(true);
		expect(feed().textContent).toContain('· live');
		expect(reads().map((r) => [r.get('path'), r.get('offset')])).toEqual([[RUNNING_LOG, '0']]);
		expect(q('log-feed-text')!.textContent).toContain('check api running');
		// the link names the running run's log, not the record's last
		expect(logLink(q('deployment-checks-log')!).dataset.path).toBe(RUNNING_LOG);
	});

	it("reads an ended run's log only once the reader opens it", async () => {
		logs[ENDED_LOG] = 'check web passed\ncheck api passed\n';
		render(example(CHECKED));
		await settle();
		expect(feed().open).toBe(false);
		expect(reads()).toEqual([]);
		feed().open = true;
		feed().dispatchEvent(new Event('toggle'));
		await settle();
		expect(reads().map((r) => r.get('path'))).toEqual([ENDED_LOG]);
		expect(q('log-feed-text')!.textContent).toContain('check api passed');
		expect(feed().textContent).not.toContain('· live');
	});

	it('folds the pane once the run ends, and opens it as the next run starts', async () => {
		const props = $state(example(CHECKING));
		render(props);
		await settle();
		expect(feed().open).toBe(true);
		props.checks = { ...props.checks, running: false, outcome: 'passed' };
		props.deployment = {
			...props.deployment,
			checks_outcome: 'passed',
			checks_log: RUNNING_LOG
		};
		flushSync();
		await settle();
		expect(text('deployment-checks-outcome')).toBe('passed');
		expect(q('deployment-checks-outcome')!.querySelector('[data-testid="agent-dot"]')).toBeNull();
		expect(feed().open).toBe(false);
		props.checks = { ...props.checks, running: true, current: 'web', outcome: undefined };
		flushSync();
		await settle();
		expect(feed().open).toBe(true);
	});

	it("shows the end of the record's log from a flai that names no log file", () => {
		const props = example(REVIEW);
		delete props.deployment.checks_log;
		render(props);
		expect(q('deployment-checks-tail')!.textContent).toContain('GET /_ready answered 503');
		expect(q('log-feed')).toBeNull();
	});

	it("says flai's refusal to read the log word for word", async () => {
		api.mockImplementation(async () => ({
			ok: false,
			status: 403,
			statusText: 'Forbidden',
			json: async () => ({ error: 'the path is outside the project' })
		}));
		render(example(CHECKING));
		await settle();
		expect(q('log-feed-error')!.textContent).toBe('the path is outside the project');
	});
});
