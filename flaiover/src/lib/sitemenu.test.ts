// S-0458: the nav rail's groups and pages, and which group and page a path belongs to.
import { describe, expect, it, vi } from 'vitest';

vi.mock('$app/paths', () => ({
	resolve: (route: string, params: Record<string, string> = {}) =>
		route.replace(/\[(\.\.\.)?(\w+)\]/, (_, __, k) => params[k] ?? '')
}));

import ActivityIcon from '@lucide/svelte/icons/activity';
import BotMessageSquareIcon from '@lucide/svelte/icons/bot-message-square';
import CircleAlertIcon from '@lucide/svelte/icons/circle-alert';
import ContainerIcon from '@lucide/svelte/icons/container';
import FlaskConicalIcon from '@lucide/svelte/icons/flask-conical';
import GavelIcon from '@lucide/svelte/icons/gavel';
import InboxIcon from '@lucide/svelte/icons/inbox';
import LayoutTemplateIcon from '@lucide/svelte/icons/layout-template';
import ServerCogIcon from '@lucide/svelte/icons/server-cog';
import RocketIcon from '@lucide/svelte/icons/rocket';
import ShipWheelIcon from '@lucide/svelte/icons/ship-wheel';
import SquareFunctionIcon from '@lucide/svelte/icons/square-function';
import { KINDS, TITLES } from './viz/catalog';
import { SITE_MENU, groupBadges, locate, siteMenu, withProject } from './sitemenu';

describe('the nav rail (S-0458)', () => {
	it('has Flow, Agents, Design, Ops, Documentation, and Configuration, each with its pages', () => {
		expect(SITE_MENU.map((g) => [g.label, g.pages.map((p) => p.label)])).toEqual([
			[
				'Flow',
				['Board', 'Assistant', 'Ledger', 'Inbox', 'Issues', 'Formulas', 'Charts', 'Workflow']
			],
			[
				'Agents',
				[
					'Orchestration',
					'Planning',
					'Analysis',
					'Story agent',
					'Explorer',
					'Verifier',
					'Activity',
					'Threads',
					'Messages'
				]
			],
			['Design', ['System', 'Components']],
			['Ops', ['Klusters', 'Deployments', 'Agent images', 'Tests', 'Main checkout']],
			['Documentation', ['System', 'Conventions', 'ADRs', 'Search']],
			[
				'Configuration',
				['Features', 'Agents', 'File System', 'Projects', 'Harnesses', 'Template upgrade', 'Host']
			]
		]);
	});

	it('gives every group and page an icon, and every page a unique key', () => {
		for (const g of SITE_MENU) {
			expect(g.icon).toBeTypeOf('function');
			for (const p of g.pages) expect(p.icon, p.label).toBeTypeOf('function');
		}
		const keys = SITE_MENU.flatMap((g) => g.pages.map((p) => p.key));
		expect(new Set(keys).size).toBe(keys.length);
		const flow = SITE_MENU[0].pages;
		expect(flow[3].icon).toBe(InboxIcon);
		expect(SITE_MENU[1].pages[6].icon).toBe(ActivityIcon);
	});

	it('links every page to its route, and Workflow to none, as still to come', () => {
		expect(SITE_MENU.map((g) => g.pages.map((p) => p.href ?? null))).toEqual([
			[
				'/board',
				'/assistant',
				'/ledger',
				'/inbox',
				'/docs/design/issues/summary.md',
				'/formulas',
				'/charts/cycle-time',
				null
			],
			[
				'/workflow/orchestrator',
				'/workflow/planner',
				'/workflow/analyzer',
				'/agents/story-agent',
				'/agents/explorer',
				'/agents/verifier',
				'/activity',
				'/threads',
				'/messages'
			],
			['/design', '/design/components'],
			['/ops/klusters', '/ops/deployments', '/ops/images', '/ops/tests', '/ops/checkout'],
			['/docs/design/system/README.md', '/docs/design/conventions/README.md', '/adrs', '/search'],
			[
				'/settings/features',
				'/settings/agents',
				'/settings/file-system',
				'/settings/projects',
				'/settings/harnesses',
				'/template-upgrade',
				'/host'
			]
		]);
		const workflow = SITE_MENU[0].pages[7];
		expect(workflow.soon).toBe(true);
		expect(workflow.path).toBeUndefined();
		expect(SITE_MENU.flatMap((g) => g.pages).filter((p) => p.soon)).toEqual([workflow]);
	});

	it('places each page and the paths below it in its group', () => {
		expect(locate('/board')).toEqual({ group: 'flow', page: 'board', child: null });
		expect(locate('/inbox')).toEqual({ group: 'flow', page: 'inbox', child: null });
		expect(locate('/charts')).toEqual({ group: 'flow', page: 'charts', child: null });
		expect(locate('/workflow/orchestrator')).toEqual({
			group: 'agents',
			page: 'orchestration',
			child: null
		});
		expect(locate('/workflow/planner')).toEqual({ group: 'agents', page: 'planning', child: null });
		expect(locate('/workflow/analyzer')).toEqual({
			group: 'agents',
			page: 'analysis',
			child: null
		});
		expect(locate('/activity')).toEqual({ group: 'agents', page: 'activity', child: null });
		expect(locate('/threads')).toEqual({ group: 'agents', page: 'threads', child: null });
		expect(locate('/messages')).toEqual({ group: 'agents', page: 'messages', child: null });
		expect(locate('/design')).toEqual({ group: 'design', page: 'design-system', child: null });
		expect(locate('/design/components')).toEqual({
			group: 'design',
			page: 'components',
			child: null
		});
		expect(locate('/docs/design/system')).toEqual({
			group: 'documentation',
			page: 'docs-system',
			child: null
		});
		expect(locate('/docs/design/system/overview.md')).toEqual({
			group: 'documentation',
			page: 'docs-system',
			child: null
		});
		expect(locate('/docs/design/conventions/git.md')).toEqual({
			group: 'documentation',
			page: 'conventions',
			child: null
		});
		expect(locate('/adrs')).toEqual({ group: 'documentation', page: 'adrs', child: null });
		expect(locate('/search')).toEqual({ group: 'documentation', page: 'search', child: null });
	});

	it('lists the charts below Charts by group, every kind once (S-0484)', () => {
		const charts = SITE_MENU[0].pages[6];
		expect(charts.key).toBe('charts');
		expect(charts.path).toBe('/charts');
		const groups = charts.children ?? [];
		expect(groups.map((g) => [g.key, g.label])).toEqual([
			['flow', 'flow'],
			['usage', 'usage'],
			['planning', 'planning'],
			['strategic', 'strategic']
		]);
		const items = groups.flatMap((g) => g.items);
		expect(items.map((c) => c.key).sort()).toEqual([...KINDS].sort());
		for (const c of items) {
			expect(c.label, c.key).toBe(TITLES[c.key]);
			expect(c.href, c.key).toBe(`/charts/${c.key}`);
		}
		const others = SITE_MENU.flatMap((g) => g.pages).filter((p) => p !== charts);
		expect(others.filter((p) => p.children)).toEqual([]);
	});

	it('names the chart a /charts path shows, and none for an unknown kind (S-0484)', () => {
		expect(locate('/charts/cycle-time')).toEqual({
			group: 'flow',
			page: 'charts',
			child: 'cycle-time'
		});
		expect(locate('/charts/throughput')).toEqual({
			group: 'flow',
			page: 'charts',
			child: 'throughput'
		});
		expect(locate('/charts/nope')).toEqual({ group: 'flow', page: 'charts', child: null });
		expect(locate('/charts/cfdx')).toEqual({ group: 'flow', page: 'charts', child: null });
		expect(locate('/charts')).toEqual({ group: 'flow', page: 'charts', child: null });
		for (const kind of KINDS) expect(locate(`/charts/${kind}`).child).toBe(kind);
		expect(locate('/board').child).toBeNull();
		expect(locate('/design/components').child).toBeNull();
		expect(locate('/license').child).toBeNull();
	});

	it('selects the longest page path that answers, Components below the design system', () => {
		expect(locate('/design/components/Button')).toEqual({
			group: 'design',
			page: 'components',
			child: null
		});
		expect(locate('/design/tokens')).toEqual({
			group: 'design',
			page: 'design-system',
			child: null
		});
		expect(locate('/design/componentsx')).toEqual({
			group: 'design',
			page: 'design-system',
			child: null
		});
	});

	it('puts Ops between Design and Documentation, with Klusters its first page (S-0580)', () => {
		const keys = SITE_MENU.map((g) => g.key);
		expect(keys.indexOf('ops')).toBe(keys.indexOf('design') + 1);
		expect(keys.indexOf('documentation')).toBe(keys.indexOf('ops') + 1);
		const ops = SITE_MENU.find((g) => g.key === 'ops')!;
		expect(ops.icon).toBe(ServerCogIcon);
		expect(ops.pages[0]).toMatchObject({
			key: 'klusters',
			label: 'Klusters',
			icon: ShipWheelIcon,
			path: '/ops/klusters',
			href: '/ops/klusters'
		});
	});

	it('places /ops/klusters on Klusters, and /ops or an unknown /ops page in Ops only (S-0580)', () => {
		expect(locate('/ops/klusters')).toEqual({ group: 'ops', page: 'klusters', child: null });
		expect(locate('/ops/klusters/k3d')).toEqual({ group: 'ops', page: 'klusters', child: null });
		expect(locate('/ops')).toEqual({ group: 'ops', page: null, child: null });
		expect(locate('/ops/unknown')).toEqual({ group: 'ops', page: null, child: null });
	});

	it('gives Ops Deployments after Klusters, at /ops/deployments (S-0581)', () => {
		const ops = SITE_MENU.find((g) => g.key === 'ops')!;
		expect(ops.pages.map((p) => p.key)).toEqual([
			'klusters',
			'deployments',
			'images',
			'tests',
			'checkout'
		]);
		expect(ops.pages[1]).toMatchObject({
			key: 'deployments',
			label: 'Deployments',
			icon: RocketIcon,
			path: '/ops/deployments',
			href: '/ops/deployments'
		});
		expect(locate('/ops/deployments')).toEqual({ group: 'ops', page: 'deployments', child: null });
		expect(locate('/ops/deployments/s-0581')).toEqual({
			group: 'ops',
			page: 'deployments',
			child: null
		});
	});

	it('gives Ops Agent images after Deployments, at /ops/images (S-0757)', () => {
		const ops = SITE_MENU.find((g) => g.key === 'ops')!;
		expect(ops.pages[2]).toMatchObject({
			key: 'images',
			label: 'Agent images',
			icon: ContainerIcon,
			path: '/ops/images',
			href: '/ops/images'
		});
		expect(locate('/ops/images')).toEqual({ group: 'ops', page: 'images', child: null });
	});

	it('gives Ops Tests after Agent images, at /ops/tests (S-0985)', () => {
		const ops = SITE_MENU.find((g) => g.key === 'ops')!;
		expect(ops.pages[3]).toMatchObject({
			key: 'tests',
			label: 'Tests',
			icon: FlaskConicalIcon,
			path: '/ops/tests',
			href: '/ops/tests'
		});
		expect(locate('/ops/tests')).toEqual({ group: 'ops', page: 'tests', child: null });
	});

	it('gives Ops Main checkout after Tests, at /ops/checkout (S-1096)', () => {
		const ops = SITE_MENU.find((g) => g.key === 'ops')!;
		expect(ops.pages[4]).toMatchObject({
			key: 'checkout',
			label: 'Main checkout',
			path: '/ops/checkout',
			href: '/ops/checkout'
		});
		expect(locate('/ops/checkout')).toEqual({ group: 'ops', page: 'checkout', child: null });
	});

	it('places each Configuration page at its own path (S-0459)', () => {
		for (const page of ['features', 'agents', 'file-system', 'projects', 'harnesses'])
			expect(locate(`/settings/${page}`), page).toEqual({
				group: 'configuration',
				page,
				child: null
			});
	});

	it('places the Host page, which is not a settings page, in Configuration (S-0489)', () => {
		expect(locate('/host')).toEqual({ group: 'configuration', page: 'host', child: null });
		expect(locate('/hosts')).toEqual({ group: null, page: null, child: null });
	});

	it('places the Template upgrade page in Configuration, before Host (S-1020)', () => {
		const configuration = SITE_MENU.find((g) => g.key === 'configuration')!;
		const keys = configuration.pages.map((p) => p.key);
		expect(keys.indexOf('template-upgrade')).toBe(keys.indexOf('host') - 1);
		expect(configuration.pages[keys.indexOf('template-upgrade')]).toMatchObject({
			key: 'template-upgrade',
			label: 'Template upgrade',
			icon: LayoutTemplateIcon,
			path: '/template-upgrade',
			href: '/template-upgrade'
		});
		expect(locate('/template-upgrade')).toEqual({
			group: 'configuration',
			page: 'template-upgrade',
			child: null
		});
		expect(locate('/template-upgrades')).toEqual({ group: null, page: null, child: null });
	});

	it('places /settings, which goes on to a page, and an unknown page in Configuration only', () => {
		expect(locate('/settings')).toEqual({ group: 'configuration', page: null, child: null });
		expect(locate('/settings/tokens')).toEqual({ group: 'configuration', page: null, child: null });
	});

	it('places a path only its group claims in the group, with no page', () => {
		expect(locate('/items/S-0458')).toEqual({ group: 'flow', page: null, child: null });
		expect(locate('/review')).toEqual({ group: 'flow', page: null, child: null });
		expect(locate('/new')).toEqual({ group: 'flow', page: null, child: null });
		expect(locate('/edit/design/system/overview.md')).toEqual({
			group: 'documentation',
			page: null,
			child: null
		});
		expect(locate('/docs')).toEqual({ group: 'documentation', page: null, child: null });
		expect(locate('/docs/docs/users/flai.md')).toEqual({
			group: 'documentation',
			page: null,
			child: null
		});
	});

	it('places nothing for a page the rail does not list, nor one that only shares a prefix', () => {
		expect(locate('/')).toEqual({ group: null, page: null, child: null });
		expect(locate('/license')).toEqual({ group: null, page: null, child: null });
		expect(locate('/login')).toEqual({ group: null, page: null, child: null });
		expect(locate('/boards')).toEqual({ group: null, page: null, child: null });
		expect(locate('/designs')).toEqual({ group: null, page: null, child: null });
		expect(locate('/settingsx')).toEqual({ group: null, page: null, child: null });
		expect(locate('/opsx')).toEqual({ group: null, page: null, child: null });
	});

	it('gives Flow the Ledger’s and the Inbox’s indicators, in page order, and no other group one', () => {
		expect(SITE_MENU.map((g) => groupBadges(g))).toEqual([['ledger', 'inbox'], [], [], [], [], []]);
	});

	it('keeps the project in a page’s href', () => {
		expect(withProject('/board', null)).toBe('/board');
		expect(withProject('/board', 'harbour')).toBe('/board?project=harbour');
		expect(withProject('/settings/agents', 'a b')).toBe('/settings/agents?project=a%20b');
	});

	it('adds the project to the query a page’s href has, before its hash (S-0878)', () => {
		expect(withProject('/ops/log?path=a.log#end', 'harbour')).toBe(
			'/ops/log?path=a.log&project=harbour#end'
		);
		expect(withProject('/board?project=other', 'harbour')).toBe('/board?project=other');
	});
});

// S-0420: the Agents group lists a page for each role agent.status reports, the orchestrator's, the
// planner's, and the analyzer's first, then the rest by name, each at /workflow/<name>.
describe('the Agents group with the roles agent.status reports (S-0420)', () => {
	/** The roles of a fixture agent.status, in its map's order: a defined role, reviewer, among them. */
	const ROLES = ['reviewer', 'curator', 'analyzer', 'orchestrator', 'planner', 'release-notes'];
	const agents = (roles: string[] | null) => siteMenu(roles).find((g) => g.key === 'agents')!;

	it('is the menu as it was while no roles are known', () => {
		expect(siteMenu(null)).toBe(SITE_MENU);
		expect(siteMenu(undefined)).toBe(SITE_MENU);
		expect(siteMenu([])).toBe(SITE_MENU);
	});

	it('lists the three first, then the curator and the defined roles by name', () => {
		expect(agents(ROLES).pages.map((p) => [p.key, p.label, p.href])).toEqual([
			['orchestration', 'Orchestration', '/workflow/orchestrator'],
			['planning', 'Planning', '/workflow/planner'],
			['analysis', 'Analysis', '/workflow/analyzer'],
			['role:curator', 'Curator', '/workflow/curator'],
			['role:release-notes', 'Release notes', '/workflow/release-notes'],
			['role:reviewer', 'Reviewer', '/workflow/reviewer'],
			['story-agent', 'Story agent', '/agents/story-agent'],
			['explorer', 'Explorer', '/agents/explorer'],
			['verifier', 'Verifier', '/agents/verifier'],
			['activity', 'Activity', '/activity'],
			['threads', 'Threads', '/threads'],
			['messages', 'Messages', '/messages']
		]);
		for (const p of agents(ROLES).pages) expect(p.icon, p.label).toBeTypeOf('function');
		const keys = siteMenu(ROLES).flatMap((g) => g.pages.map((p) => p.key));
		expect(new Set(keys).size).toBe(keys.length);
	});

	it('changes no other group', () => {
		const others = (menu: typeof SITE_MENU) => menu.filter((g) => g.key !== 'agents');
		expect(others(siteMenu(ROLES))).toEqual(others(SITE_MENU));
	});

	it('lists only the roles reported, and leaves out a name that is not a role’s', () => {
		expect(agents(['planner', 'reviewer', 'Bad Name', '../x']).pages.map((p) => p.label)).toEqual([
			'Planning',
			'Reviewer',
			'Story agent',
			'Explorer',
			'Verifier',
			'Activity',
			'Threads',
			'Messages'
		]);
	});

	it('places a role’s page in Agents, and one it does not list in the group with no page', () => {
		const menu = siteMenu(ROLES);
		expect(locate('/workflow/reviewer', menu)).toEqual({
			group: 'agents',
			page: 'role:reviewer',
			child: null
		});
		expect(locate('/workflow/planner', menu)).toEqual({
			group: 'agents',
			page: 'planning',
			child: null
		});
		expect(locate('/workflow/reviewer')).toEqual({ group: 'agents', page: null, child: null });
		expect(locate('/workflow/nobody', menu)).toEqual({ group: 'agents', page: null, child: null });
	});
});

// S-0955: the Assistant page of the operator's conversations, beneath Board in Flow, with a key of
// its own, apart from the Agents group's Assistant, the assistant's role page.
describe('the Assistant page in the Flow group (S-0955)', () => {
	const flow = (menu: typeof SITE_MENU) => menu.find((g) => g.key === 'flow')!;

	it('lists Assistant at /assistant beneath Board, with or without the roles reported', () => {
		for (const menu of [SITE_MENU, siteMenu(['planner', 'assistant'])]) {
			const pages = flow(menu).pages;
			expect(pages.slice(0, 2).map((p) => [p.key, p.label, p.href])).toEqual([
				['board', 'Board', '/board'],
				['assistant', 'Assistant', '/assistant']
			]);
			expect(pages[1].icon).toBe(BotMessageSquareIcon);
		}
	});

	it('keeps it apart from the Agents group’s Assistant, its own page at its own path', () => {
		const menu = siteMenu(['planner', 'assistant']);
		const assistants = menu.flatMap((g) =>
			g.pages.filter((p) => p.label === 'Assistant').map((p) => [g.key, p.key, p.href])
		);
		expect(assistants).toEqual([
			['flow', 'assistant', '/assistant'],
			['agents', 'role:assistant', '/workflow/assistant']
		]);
		const both = menu.flatMap((g) => g.pages.filter((p) => p.label === 'Assistant'));
		expect(both[0].icon).not.toBe(both[1].icon);
		expect(locate('/assistant', menu)).toEqual({ group: 'flow', page: 'assistant', child: null });
		expect(locate('/assistant')).toEqual({ group: 'flow', page: 'assistant', child: null });
		expect(locate('/workflow/assistant', menu)).toEqual({
			group: 'agents',
			page: 'role:assistant',
			child: null
		});
	});
});

// S-0956: the assistant's page, a route of its own, comes after the three, before the curator and the
// defined roles, while agent.status reports the assistant.
describe('the assistant’s page in the Agents group (S-0956)', () => {
	const agents = (roles: string[]) => siteMenu(roles).find((g) => g.key === 'agents')!;
	const roles = (roles: string[]) =>
		agents(roles)
			.pages.filter((p) => p.path?.startsWith('/workflow/'))
			.map((p) => [p.key, p.label, p.href]);

	it('lists Assistant at /workflow/assistant after the three and before the rest', () => {
		expect(
			roles(['reviewer', 'assistant', 'curator', 'analyzer', 'orchestrator', 'planner'])
		).toEqual([
			['orchestration', 'Orchestration', '/workflow/orchestrator'],
			['planning', 'Planning', '/workflow/planner'],
			['analysis', 'Analysis', '/workflow/analyzer'],
			['role:assistant', 'Assistant', '/workflow/assistant'],
			['role:curator', 'Curator', '/workflow/curator'],
			['role:reviewer', 'Reviewer', '/workflow/reviewer']
		]);
		const assistant = agents(['assistant']).pages.find((p) => p.key === 'role:assistant')!;
		expect(assistant.icon).toBeTypeOf('function');
	});

	it('leaves it out while agent.status does not report the assistant, and before it answers', () => {
		expect(roles(['planner', 'curator']).map(([key]) => key)).toEqual(['planning', 'role:curator']);
		const keys = SITE_MENU.flatMap((g) => g.pages.map((p) => p.key));
		expect(keys).not.toContain('role:assistant');
	});

	it('marks it as the page shown at its path', () => {
		expect(locate('/workflow/assistant', siteMenu(['planner', 'assistant']))).toEqual({
			group: 'agents',
			page: 'role:assistant',
			child: null
		});
	});
});

// S-0950: the story's agent, the explorer, and the verifier each have a page in the Agents group,
// after the roles' pages and before Activity, each at /agents/<name>.
describe('the story agents’ pages in the Agents group (S-0950)', () => {
	const agents = (menu: typeof SITE_MENU) => menu.find((g) => g.key === 'agents')!;
	const STORY_AGENT_PAGES = [
		['story-agent', 'Story agent', '/agents/story-agent'],
		['explorer', 'Explorer', '/agents/explorer'],
		['verifier', 'Verifier', '/agents/verifier']
	];

	it('opens each at /agents/<name>, with an icon of its own, with or without the roles reported', () => {
		for (const menu of [SITE_MENU, siteMenu(['planner', 'curator'])]) {
			const pages = agents(menu).pages.filter((p) => p.path?.startsWith('/agents/'));
			expect(pages.map((p) => [p.key, p.label, p.href])).toEqual(STORY_AGENT_PAGES);
			expect(new Set(pages.map((p) => p.icon)).size).toBe(3);
			for (const p of pages) expect(p.icon, p.label).toBeTypeOf('function');
		}
	});

	it('comes after the roles’ pages and before Activity', () => {
		const labels = agents(siteMenu(['planner', 'reviewer'])).pages.map((p) => p.label);
		expect(labels).toEqual([
			'Planning',
			'Reviewer',
			'Story agent',
			'Explorer',
			'Verifier',
			'Activity',
			'Threads',
			'Messages'
		]);
	});

	it('marks each page as the one shown at its path, and an unknown agent in the group with no page', () => {
		for (const [key, , href] of STORY_AGENT_PAGES) {
			expect(locate(href)).toEqual({ group: 'agents', page: key, child: null });
			expect(locate(href, siteMenu(['planner']))).toEqual({
				group: 'agents',
				page: key,
				child: null
			});
		}
		expect(locate('/agents/nobody')).toEqual({ group: 'agents', page: null, child: null });
		expect(locate('/settings/agents')).toEqual({
			group: 'configuration',
			page: 'agents',
			child: null
		});
	});
});

// S-0964: the Issues page is in Flow, directly after the Inbox, and no longer in Documentation.
describe('the Issues page in the Flow group (S-0964)', () => {
	const group = (menu: typeof SITE_MENU, key: string) => menu.find((g) => g.key === key)!;

	it('lists Issues directly after Inbox in Flow, and not in Documentation', () => {
		for (const menu of [SITE_MENU, siteMenu(['planner', 'assistant'])]) {
			const keys = group(menu, 'flow').pages.map((p) => p.key);
			expect(keys.indexOf('issues')).toBe(keys.indexOf('inbox') + 1);
			expect(group(menu, 'documentation').pages.map((p) => p.key)).not.toContain('issues');
			expect(menu.flatMap((g) => g.pages).filter((p) => p.key === 'issues')).toHaveLength(1);
		}
		const issues = group(SITE_MENU, 'flow').pages.find((p) => p.key === 'issues')!;
		expect(issues).toMatchObject({
			label: 'Issues',
			path: '/docs/design/issues',
			href: '/docs/design/issues/summary.md'
		});
		expect(issues.icon).toBe(CircleAlertIcon);
	});

	it('places the summary and every issue under Flow’s Issues, and the rest of /docs in Documentation', () => {
		expect(locate('/docs/design/issues/summary.md')).toEqual({
			group: 'flow',
			page: 'issues',
			child: null
		});
		expect(locate('/docs/design/issues/I-0001-golangci-lint-version-mismatch.md')).toEqual({
			group: 'flow',
			page: 'issues',
			child: null
		});
		expect(locate('/docs/design/issues')).toEqual({ group: 'flow', page: 'issues', child: null });
		expect(locate('/docs/design/issuesx')).toEqual({
			group: 'documentation',
			page: null,
			child: null
		});
		expect(locate('/docs/design/system/overview.md')).toEqual({
			group: 'documentation',
			page: 'docs-system',
			child: null
		});
	});
});

// S-0984: the Formulas page is in Flow, directly after Issues, at /formulas.
describe('the Formulas page in the Flow group (S-0984)', () => {
	it('lists Formulas directly after Issues in Flow, with or without the roles reported', () => {
		for (const menu of [SITE_MENU, siteMenu(['planner', 'assistant'])]) {
			const flow = menu.find((g) => g.key === 'flow')!;
			const keys = flow.pages.map((p) => p.key);
			expect(keys.indexOf('formulas')).toBe(keys.indexOf('issues') + 1);
			expect(flow.pages.find((p) => p.key === 'formulas')).toMatchObject({
				label: 'Formulas',
				icon: SquareFunctionIcon,
				path: '/formulas',
				href: '/formulas'
			});
		}
	});

	it('places /formulas on Flow’s Formulas, and a path that only shares its prefix nowhere', () => {
		expect(locate('/formulas')).toEqual({ group: 'flow', page: 'formulas', child: null });
		expect(locate('/formulasx')).toEqual({ group: null, page: null, child: null });
	});
});

// S-1141: the Ledger page is in Flow, between Assistant and the Inbox, at /ledger.
describe('the Ledger page in the Flow group (S-1141)', () => {
	it('lists Ledger between Assistant and Inbox, with or without the roles reported', () => {
		for (const menu of [SITE_MENU, siteMenu(['planner', 'assistant'])]) {
			const pages = menu.find((g) => g.key === 'flow')!.pages;
			const at = pages.findIndex((p) => p.key === 'ledger');
			expect([pages[at - 1].key, pages[at + 1].key]).toEqual(['assistant', 'inbox']);
			expect(pages[at]).toMatchObject({
				label: 'Ledger',
				icon: GavelIcon,
				path: '/ledger',
				href: '/ledger',
				badge: 'ledger'
			});
			const icons = menu.flatMap((g) => [g.icon, ...g.pages.map((p) => p.icon)]);
			expect(icons.filter((icon) => icon === GavelIcon)).toHaveLength(1);
		}
	});

	it('places /ledger on Flow’s Ledger, and a path that only shares its prefix nowhere', () => {
		expect(locate('/ledger')).toEqual({ group: 'flow', page: 'ledger', child: null });
		expect(locate('/ledgerx')).toEqual({ group: null, page: null, child: null });
	});
});
