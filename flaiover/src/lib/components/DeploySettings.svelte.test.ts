// S-0595, ADR-0263: DeploySettings edits the kluster: block's deploy setup through settings.manifest:
// the namespace, one build command or one build per component, the deploy and teardown commands,
// the timeout, and kluster.agent_namespaces (S-0830, I-0356), each command one argument a line. Components are rows, added, removed, and moved,
// saved as the JSON list flai manifest set takes; switching between one build and components unsets
// the other, since a block takes one. flai's refusals are shown beside their field. With settings
// off nothing can be saved. After a save it reads kluster.status again and gives it to saved.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import type { KlusterSetting, KlusterStatus } from '$lib/server/repo';
import type { Flow } from '$lib/lanes';
import { baselineFlow, renamedFlow } from '$lib/lanes.fixture';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));
vi.mock('$app/paths', () => ({
	resolve: (route: string, params?: Record<string, string>) =>
		params ? route.replace(/\[(?:\.\.\.)?(\w+)\]/g, (_, k: string) => params[k]) : route
}));

import DeploySettings from './DeploySettings.svelte';

/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const STORY = ['S-0042', '/items/S-0042', '_blank'];
const answer = (body: unknown, status = 200) => ({
	ok: status < 400,
	status,
	statusText: '',
	json: async () => body
});
const settle = async () => {
	for (let i = 0; i < 20; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};

const KIND: Record<string, KlusterSetting['kind']> = {
	'kluster.build': 'command',
	'kluster.deploy': 'command',
	'kluster.teardown': 'command',
	'kluster.timeout': 'duration',
	'kluster.components': 'components',
	'kluster.agent_namespaces': 'number'
};
const setting = (key: string, over: Partial<KlusterSetting> = {}): KlusterSetting => ({
	key,
	kind: KIND[key] ?? 'text',
	meaning: `what ${key} does`,
	set: false,
	...over
});
const SETTINGS = [
	setting('kluster.config', { value: 'kluster.yaml', set: true }),
	setting('kluster.namespace', { default: 'p' }),
	setting('kluster.build', { value: ['scripts/build.sh'], set: true }),
	setting('kluster.components'),
	setting('kluster.deploy', { value: ['scripts/kluster-deploy.sh'], set: true }),
	setting('kluster.teardown'),
	setting('kluster.timeout', { default: '30m' }),
	setting('kluster.agent_namespaces', { default: '2', whole: true, value: 3, set: true })
];
const COMPONENTS = SETTINGS.map((s) =>
	s.key === 'kluster.build'
		? { ...s, value: undefined, set: false }
		: s.key === 'kluster.components'
			? {
					...s,
					value: [
						{ name: 'api', build: ['scripts/build.sh', 'api'] },
						{ name: 'web', build: ['scripts/build.sh', 'web'] }
					],
					set: true
				}
			: s
);
const STATUS = { enabled: true, enable: 'x', block: true, settings: SETTINGS } as KlusterStatus;

const q = (id: string) => document.querySelector(`[data-testid="${id}"]`);
const all = (id: string) => [...document.querySelectorAll(`[data-testid="${id}"]`)];
const buttonNamed = (name: string) =>
	[...document.querySelectorAll<HTMLButtonElement>('button')].find(
		(b) => b.textContent!.trim() === name
	);
const writesTo = (path: string) =>
	api.mock.calls.filter(([p, init]) => p === path && (init as RequestInit)?.method === 'POST');
const sent = (path: string, n = 0) =>
	JSON.parse(String((writesTo(path)[n][1] as RequestInit).body)) as Record<string, unknown>;
const type = (el: HTMLInputElement | HTMLTextAreaElement, value: string) => {
	el.value = value;
	el.dispatchEvent(new Event('input'));
	flushSync();
};
const fieldOf = (key: string) =>
	q(`field-${key}`)!.querySelector<HTMLInputElement | HTMLTextAreaElement>('input, textarea')!;
const pick = (value: 'one' | 'components') => {
	const r = q('kluster-build-mode')!.querySelector<HTMLInputElement>(`input[value="${value}"]`)!;
	r.checked = true;
	r.dispatchEvent(new Event('change'));
	flushSync();
};

describe('DeploySettings (S-0595, ADR-0263)', () => {
	let c: ReturnType<typeof mount> | undefined;
	let writes: Record<string, ReturnType<typeof answer>> = {};
	let flow: Flow = baselineFlow;
	let epics: unknown[] = [];
	const saved = vi.fn();

	/** Mounts the form with props a test may change, as a page does when it reads the settings again. */
	const show = async (over: Record<string, unknown> = {}) => {
		const props = $state({
			settings: SETTINGS,
			settingsOn: true,
			settingsEnable: 'flai serve enable settings',
			deployable: true,
			saved,
			...over
		});
		c = mount(DeploySettings, { target: document.body, props });
		await settle();
		return props;
	};

	beforeEach(() => {
		localStorage.clear();
		writes = {};
		flow = baselineFlow;
		epics = [
			{ id: 'E-0001', title: 'Ship it', status: 'in-progress' },
			{ id: 'E-0002', title: 'Old', status: 'done' }
		];
		saved.mockReset();
		api.mockReset();
		api.mockImplementation(async (path: string, init?: RequestInit) => {
			if (init?.method === 'POST') {
				const w = writes[path];
				if (!w) throw new Error(`unexpected POST ${path}`);
				return w;
			}
			if (path === '/api/kluster') return answer(STATUS);
			if (path === '/api/board') return answer(flow);
			if (path === '/api/items?type=epic&archived=false') return answer(epics);
			throw new Error(`unexpected ${path}`);
		});
	});
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		document.body.innerHTML = '';
		localStorage.clear();
	});

	/** The settings as read again: each named key with a new value. */
	const readAgain = (
		from: KlusterSetting[],
		values: Record<string, KlusterSetting['value']>
	): KlusterSetting[] =>
		from.map((s) => (s.key in values ? { ...s, value: values[s.key], set: true } : s));
	/** The keys of the form drafts kept in the browser. */
	const drafts = () =>
		Array.from({ length: localStorage.length }, (_, i) => localStorage.key(i)!).filter((k) =>
			k.startsWith('flaiover-draft')
		);

	it('saves a changed command as its argument list, and gives saved the status again', async () => {
		await show();
		type(fieldOf('kluster.deploy'), 'scripts/kluster-deploy.sh\n--wait\n');
		writes['/api/settings'] = answer({ commit: 'def5678abc' });
		buttonNamed('Save')!.click();
		await settle();
		expect(sent('/api/settings')).toEqual({
			kind: 'manifest',
			set: { 'kluster.deploy': ['scripts/kluster-deploy.sh', '--wait'] }
		});
		expect(q('kluster-save-deploy')!.textContent).toContain('def5678');
		expect(saved).toHaveBeenCalledWith(STATUS);
	});

	it('says when nothing changed, and unsets an emptied command', async () => {
		await show();
		buttonNamed('Save')!.click();
		await settle();
		expect(writesTo('/api/settings')).toEqual([]);
		expect(q('kluster-save-deploy')!.textContent).toContain('Nothing changed');
		type(fieldOf('kluster.deploy'), '');
		writes['/api/settings'] = answer({});
		buttonNamed('Save')!.click();
		await settle();
		expect(sent('/api/settings')).toEqual({ kind: 'manifest', unset: ['kluster.deploy'] });
	});

	// I-0356: the form showed no field for kluster.agent_namespaces, so the operator had to run
	// flai manifest set to change how many stories in progress may hold a namespace.
	it('shows kluster.agent_namespaces as its digits, saves a change, and unsets it emptied (I-0356)', async () => {
		await show();
		const f = fieldOf('kluster.agent_namespaces') as HTMLInputElement;
		expect(f.value).toBe('3');
		expect(f.placeholder).toBe('2');
		expect(f.getAttribute('inputmode')).toBe('numeric');
		type(f, ' 5 ');
		writes['/api/settings'] = answer({});
		buttonNamed('Save')!.click();
		await settle();
		expect(sent('/api/settings')).toEqual({
			kind: 'manifest',
			set: { 'kluster.agent_namespaces': '5' }
		});
		type(f, '');
		buttonNamed('Save')!.click();
		await settle();
		expect(sent('/api/settings', 1)).toEqual({
			kind: 'manifest',
			unset: ['kluster.agent_namespaces']
		});
	});

	it('shows the components as rows and saves them as the JSON list', async () => {
		await show({ settings: COMPONENTS });
		expect(all('component-row')).toHaveLength(2);
		expect(fieldOf('kluster.namespace')).toBeTruthy();
		expect(q('field-kluster.build')).toBeNull();
		buttonNamed('Add a component')!.click();
		flushSync();
		const names = all('component-name') as HTMLInputElement[];
		const builds = all('component-build') as HTMLTextAreaElement[];
		type(names[2], 'worker');
		type(builds[2], 'scripts/build.sh\nworker');
		writes['/api/settings'] = answer({});
		buttonNamed('Save')!.click();
		await settle();
		expect(sent('/api/settings')).toEqual({
			kind: 'manifest',
			set: {
				'kluster.components': [
					{ name: 'api', build: ['scripts/build.sh', 'api'] },
					{ name: 'web', build: ['scripts/build.sh', 'web'] },
					{ name: 'worker', build: ['scripts/build.sh', 'worker'] }
				]
			}
		});
	});

	it('removes and moves a component', async () => {
		await show({ settings: COMPONENTS });
		[...document.querySelectorAll<HTMLButtonElement>('button')]
			.find((b) => b.getAttribute('aria-label') === 'Move web up')!
			.click();
		flushSync();
		expect((all('component-name') as HTMLInputElement[]).map((i) => i.value)).toEqual([
			'web',
			'api'
		]);
		(all('component-row')[1].querySelector('button:last-of-type') as HTMLButtonElement).click();
		flushSync();
		expect(all('component-row')).toHaveLength(1);
		writes['/api/settings'] = answer({});
		buttonNamed('Save')!.click();
		await settle();
		expect(sent('/api/settings')).toEqual({
			kind: 'manifest',
			set: { 'kluster.components': [{ name: 'web', build: ['scripts/build.sh', 'web'] }] }
		});
	});

	it('switching from one build to components unsets kluster.build in the same save', async () => {
		await show();
		pick('components');
		expect(all('component-row')).toHaveLength(0);
		buttonNamed('Add a component')!.click();
		flushSync();
		type(all('component-name')[0] as HTMLInputElement, 'api');
		type(all('component-build')[0] as HTMLTextAreaElement, 'scripts/build.sh');
		writes['/api/settings'] = answer({});
		buttonNamed('Save')!.click();
		await settle();
		expect(sent('/api/settings')).toEqual({
			kind: 'manifest',
			set: { 'kluster.components': [{ name: 'api', build: ['scripts/build.sh'] }] },
			unset: ['kluster.build']
		});
	});

	it('switching from components to one build unsets kluster.components', async () => {
		await show({ settings: COMPONENTS });
		pick('one');
		type(fieldOf('kluster.build'), 'scripts/build-all.sh');
		writes['/api/settings'] = answer({});
		buttonNamed('Save')!.click();
		await settle();
		expect(sent('/api/settings')).toEqual({
			kind: 'manifest',
			set: { 'kluster.build': ['scripts/build-all.sh'] },
			unset: ['kluster.components']
		});
	});

	it("shows a refused field with flai's reason beside it", async () => {
		await show({ settings: COMPONENTS });
		type(all('component-name')[0] as HTMLInputElement, 'API');
		const reason = 'kluster.components[1].name "API" is not a DNS label';
		writes['/api/settings'] = answer(
			{ error: 'refused', refused: [{ field: 'kluster.components', reason }] },
			422
		);
		buttonNamed('Save')!.click();
		await settle();
		expect(q('refused-kluster.components')!.textContent).toBe(reason);
		expect(q('kluster-save-deploy')!.textContent).toContain('flai refused what is marked');
		expect(saved).not.toHaveBeenCalled();
	});

	it('with settings off says the one host step and saves nothing', async () => {
		await show({ settingsOn: false });
		expect(q('deploy-settings-off')!.textContent).toContain('flai serve enable settings');
		expect(fieldOf('kluster.deploy').disabled).toBe(true);
		expect(buttonNamed('Save')!.disabled).toBe(true);
		expect((q('kluster-build-mode')!.querySelector('input') as HTMLInputElement).disabled).toBe(
			true
		);
	});

	it('leaves the settings notice to a page that says it elsewhere', async () => {
		await show({ settingsOn: false, notice: false });
		expect(q('deploy-settings-off')).toBeNull();
	});

	it('says no story is deployed while the deploy is unset', async () => {
		await show({ deployable: false });
		expect(q('kluster-no-deploy')!.textContent).toContain('no story is deployed');
	});

	it('offers no choice of components to a flai that lists none', async () => {
		await show({ settings: SETTINGS.filter((s) => s.key !== 'kluster.components') });
		expect(q('kluster-build-mode')).toBeNull();
		expect(fieldOf('kluster.build')).toBeTruthy();
	});

	it('makes a backlog story for an agent that names the components, and links it', async () => {
		await show({ settings: COMPONENTS });
		writes['/api/items'] = answer({ item: { id: 'S-0042' } });
		buttonNamed('Write these with an agent')!.click();
		await settle();
		const body = sent('/api/items');
		expect(body).toMatchObject({ type: 'story', parent: 'E-0001', nature: 'feature' });
		expect(String(body.title)).toContain('build, deploy, and teardown scripts');
		expect(String(body.body)).toContain('Its components are api, web');
		expect(q('kluster-agent-made')!.querySelector('a')!.getAttribute('href')).toBe('/items/S-0042');
	});

	it('offers the epics open by their lane’s kind on a workflow that renames its states (I-0399)', async () => {
		flow = renamedFlow;
		epics = [
			{ id: 'E-0001', title: 'Shipped', status: 'shipped' },
			{ id: 'E-0002', title: 'Dropped', status: 'dropped' },
			{ id: 'E-0003', title: 'Queued', status: 'queued' }
		];
		await show();
		const options = [...document.querySelectorAll<HTMLOptionElement>('select option')];
		expect(options.map((o) => o.value)).toEqual(['E-0003']);
	});

	// S-0871: a live read of the settings refilled the form whole and threw away an edit in progress.
	it('keeps a changed field and shows the new read in an untouched one (S-0871)', async () => {
		const props = await show();
		type(fieldOf('kluster.deploy'), 'scripts/deploy-mine.sh');
		props.settings = readAgain(SETTINGS, {
			'kluster.deploy': ['scripts/deploy-theirs.sh'],
			'kluster.teardown': ['scripts/down.sh']
		});
		await settle();
		expect(fieldOf('kluster.deploy').value).toBe('scripts/deploy-mine.sh');
		expect(fieldOf('kluster.teardown').value).toBe('scripts/down.sh');
		writes['/api/settings'] = answer({});
		buttonNamed('Save')!.click();
		await settle();
		expect(sent('/api/settings')).toEqual({
			kind: 'manifest',
			set: { 'kluster.deploy': ['scripts/deploy-mine.sh'] }
		});
	});

	it('keeps changed component rows whole, and takes a new read of rows left alone (S-0871)', async () => {
		const props = await show({ settings: COMPONENTS });
		const rebuilt = [{ name: 'api', build: ['scripts/build.sh', 'api', '--fast'] }];
		props.settings = readAgain(COMPONENTS, { 'kluster.components': rebuilt });
		await settle();
		expect((all('component-name') as HTMLInputElement[]).map((i) => i.value)).toEqual(['api']);
		buttonNamed('Add a component')!.click();
		flushSync();
		type(all('component-name')[1] as HTMLInputElement, 'worker');
		props.settings = readAgain(COMPONENTS, {
			'kluster.components': [{ name: 'web', build: ['scripts/build.sh', 'web'] }]
		});
		await settle();
		expect((all('component-name') as HTMLInputElement[]).map((i) => i.value)).toEqual([
			'api',
			'worker'
		]);
	});

	it('keeps an unsaved edit across a remount, over the read it mounts with (S-0871)', async () => {
		await show();
		type(fieldOf('kluster.deploy'), 'scripts/deploy-mine.sh');
		unmount(c!);
		c = undefined;
		document.body.innerHTML = '';
		await show({ settings: readAgain(SETTINGS, { 'kluster.timeout': '45m' }) });
		expect(fieldOf('kluster.deploy').value).toBe('scripts/deploy-mine.sh');
		expect(fieldOf('kluster.timeout').value).toBe('45m');
	});

	it('forgets the edit once flai accepts its save (S-0871)', async () => {
		await show();
		type(fieldOf('kluster.deploy'), 'scripts/deploy-mine.sh');
		expect(drafts()).toHaveLength(1);
		writes['/api/settings'] = answer({ commit: 'abc1234' });
		buttonNamed('Save')!.click();
		await settle();
		expect(drafts()).toEqual([]);
		unmount(c!);
		c = undefined;
		document.body.innerHTML = '';
		await show();
		expect(fieldOf('kluster.deploy').value).toBe('scripts/kluster-deploy.sh');
	});

	describe('the IDs flai names (S-1084)', () => {
		const refuse = (key: string, reason: string) =>
			(writes['/api/settings'] = answer({ refused: [{ field: key, reason }] }, 422));
		const save = async () => {
			buttonNamed('Save')!.click();
			await settle();
		};

		it('links them in the reason beside a refused field, in a new tab, keeping what was typed', async () => {
			await show();
			type(fieldOf('kluster.namespace'), 's-0042');
			refuse('kluster.namespace', 'S-0042 holds that namespace');
			await save();
			const beside = q('refused-kluster.namespace')!;
			expect(beside.textContent).toBe('S-0042 holds that namespace');
			expect(leads(beside)).toEqual([STORY]);
			expect(q('field-kluster.namespace')!.contains(beside)).toBe(true);
			expect(leads(q('kluster-save-deploy')!)).toEqual([]);
			expect(fieldOf('kluster.namespace').value).toBe('s-0042');
		});

		it('links them in the reason beside the components', async () => {
			await show({ settings: COMPONENTS });
			type(all('component-name')[0] as HTMLInputElement, 'gateway');
			refuse('kluster.components', 'S-0042 builds gateway');
			await save();
			expect(leads(q('refused-kluster.components')!)).toEqual([STORY]);
		});

		it('links them in a refusal with only an error, and in why flai could not be reached', async () => {
			await show();
			type(fieldOf('kluster.namespace'), 'q');
			writes['/api/settings'] = answer({ error: 'S-0042 is writing system-flow.yaml' }, 409);
			await save();
			expect(q('kluster-save-deploy')!.textContent).toBe('S-0042 is writing system-flow.yaml');
			expect(leads(q('kluster-save-deploy')!)).toEqual([STORY]);
			api.mockRejectedValue(new Error('no answer while S-0042 deploys'));
			await save();
			expect(q('kluster-save-deploy')!.textContent).toBe('no answer while S-0042 deploys');
			expect(leads(q('kluster-save-deploy')!)).toEqual([STORY]);
		});

		it('links them in why the story for an agent was not created', async () => {
			await show();
			writes['/api/items'] = answer({ error: 'S-0042 has that title' }, 409);
			buttonNamed('Write these with an agent')!.click();
			await settle();
			const said = q('kluster-agent-said')!;
			expect(said.textContent).toBe('The story was not created: S-0042 has that title');
			expect(leads(said)).toEqual([STORY]);
		});

		it('reads a save that passed as before, with no link', async () => {
			await show();
			type(fieldOf('kluster.namespace'), 'q');
			writes['/api/settings'] = answer({ commit: 'def5678abc' });
			await save();
			expect(q('kluster-save-deploy')!.textContent).toBe('Saved in def5678.');
			expect(leads(q('kluster-save-deploy')!)).toEqual([]);
		});
	});
});
