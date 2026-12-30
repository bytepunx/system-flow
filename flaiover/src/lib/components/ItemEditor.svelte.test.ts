import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount } from 'svelte';
import ItemEditor from './ItemEditor.svelte';

const api = vi.fn();
vi.mock('$lib/api', () => ({ api: (...args: unknown[]) => api(...args) }));

const settle = async () => {
	for (let i = 0; i < 6; i++) await new Promise((r) => setTimeout(r, 0));
	flushSync();
};
const view = {
	id: 'S-0007',
	type: 'story',
	status: 'ready',
	title: 'A plain story',
	nature: 'feature',
	tags: ['cli'],
	touches: ['flai/cmd'],
	parent: 'E-0001',
	body: '## Goal\nx\n\n## Acceptance criteria\n- [ ] it works\n',
	path: 'wip/kanban/stories/S-0007-a-plain-story.md',
	hash: 'a'.repeat(64),
	editable: true,
	natures: ['feature', 'improvement', 'remediation', 'research', 'experiment'],
	parents: [
		{ id: 'E-0001', title: 'First' },
		{ id: 'E-0002', title: 'Second' }
	]
};
const answer = (status: number, body: unknown) => ({
	ok: status < 400,
	status,
	statusText: String(status),
	json: async () => body
});
const type = (selector: string, value: string) => {
	const el = document.querySelector<HTMLInputElement | HTMLTextAreaElement>(selector)!;
	el.value = value;
	el.dispatchEvent(new Event('input', { bubbles: true }));
	flushSync();
};
/** Each ID link inside an element: its ID, where it leads, and the tab it opens in (S-1084). */
const leads = (el: Element) =>
	[...el.querySelectorAll<HTMLAnchorElement>('a[data-id]')].map((a) => [
		a.dataset.id,
		a.getAttribute('href'),
		a.getAttribute('target')
	]);
const STORY = ['S-0042', '/items/S-0042', '_blank'];
const submit = async () => {
	document
		.querySelector('form')!
		.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
	await settle();
};
// A localStorage of the test's own, so that no case's kept edits reach the next (S-0871).
const fakeStorage = () => {
	const data = new Map<string, string>();
	return {
		getItem: (k: string) => data.get(k) ?? null,
		setItem: (k: string, v: string) => void data.set(k, v),
		removeItem: (k: string) => void data.delete(k),
		clear: () => data.clear()
	};
};
const sent = () => {
	const put = api.mock.calls.filter((c) => c[1]?.method === 'PUT').at(-1)!;
	return JSON.parse(put[1].body as string);
};

describe('ItemEditor (S-0085)', () => {
	let c: ReturnType<typeof mount> | undefined;
	const saved = vi.fn();
	const cancelled = vi.fn();
	const mountIt = async () => {
		c = mount(ItemEditor, {
			target: document.body,
			props: { id: 'S-0007', oncancel: cancelled, onsaved: saved }
		});
		await settle();
	};
	beforeEach(() => vi.stubGlobal('localStorage', fakeStorage()));
	afterEach(() => {
		if (c) unmount(c);
		c = undefined;
		api.mockReset();
		saved.mockReset();
		cancelled.mockReset();
		document.body.innerHTML = '';
		vi.unstubAllGlobals();
	});

	it('shows the fields, says what stays flai’s, and sends only what changed, with the hash', async () => {
		api.mockImplementation((_url: string, init?: { method?: string }) =>
			Promise.resolve(
				init?.method === 'PUT' ? answer(200, { changed: ['title', 'tags'] }) : answer(200, view)
			)
		);
		await mountIt();
		expect(api).toHaveBeenCalledWith('/api/items/S-0007/edit');
		const text = document.body.textContent!.replace(/\s+/g, ' ');
		expect(text).toContain('S-0007');
		expect(text).toContain('the status changes by moving the card');
		const save = document.querySelector<HTMLButtonElement>('[data-testid="edit-save"]')!;
		expect(save.disabled).toBe(true); // nothing changed yet
		type('[data-testid="edit-title"]', 'A better name');
		type('input[placeholder="comma separated"]', 'cli, dashboard');
		expect(save.disabled).toBe(false);
		await submit();
		expect(sent()).toEqual({
			title: 'A better name',
			tags: ['cli', 'dashboard'],
			hash: view.hash
		});
		expect(saved).toHaveBeenCalledWith(['title', 'tags']);
	});

	it('lists the paths that complete what is typed in Touches, and saves the one taken (S-0872)', async () => {
		api.mockImplementation((url: string, init?: { method?: string }) =>
			Promise.resolve(
				init?.method === 'PUT'
					? answer(200, { changed: ['touches'] })
					: url.startsWith('/api/paths?')
						? answer(200, {
								prefix: 'flai/c',
								entries: [{ path: 'flai/cmd/', dir: true }],
								truncated: false
							})
						: answer(200, view)
			)
		);
		await mountIt();
		const touches = document.querySelector<HTMLInputElement>('[data-testid="edit-touches"]')!;
		expect(touches.placeholder).toBe('paths or components, comma separated');
		expect(document.querySelector('label[for="edit-touches"]')!.textContent).toBe('Touches');
		touches.focus();
		type('[data-testid="edit-touches"]', 'flai/c');
		await new Promise((r) => setTimeout(r, 200));
		await settle();
		expect(api).toHaveBeenCalledWith('/api/paths?prefix=flai%2Fc');
		const option = document.querySelector<HTMLElement>('[role="option"]')!;
		expect(option.textContent!.trim()).toBe('flai/cmd/');
		option.dispatchEvent(new MouseEvent('mousedown', { bubbles: true, cancelable: true }));
		flushSync();
		expect(touches.value).toBe('flai/cmd/');
		await submit();
		expect(sent()).toEqual({ touches: ['flai/cmd/'], hash: view.hash });
	});

	it('keeps the text and lists the findings when the check refuses', async () => {
		api.mockImplementation((_url: string, init?: { method?: string }) =>
			Promise.resolve(
				init?.method === 'PUT'
					? answer(422, {
							error: 'flai check has 1 finding(s) with this change; nothing was changed',
							findings: [
								{
									path: view.path,
									line: 1,
									level: 'error',
									rule: 'story.criteria',
									message: 'a ready story needs acceptance criteria'
								}
							]
						})
					: answer(200, view)
			)
		);
		await mountIt();
		type('[data-testid="edit-body"]', '## Goal\nNo criteria.\n');
		await submit();
		const err = document.querySelector('[data-testid="edit-error"]')!.textContent!;
		expect(err).toContain(
			`${view.path}:1: error: story.criteria: a ready story needs acceptance criteria`
		);
		expect(err).toContain('your text is still here');
		expect(
			document.querySelector<HTMLTextAreaElement>('[data-testid="edit-body"]')!.value
		).toContain('No criteria.');
		expect(saved).not.toHaveBeenCalled();
	});

	it('shows a conflict and lets the designer load the current version or save over it', async () => {
		let puts = 0;
		api.mockImplementation((_url: string, init?: { method?: string }) => {
			if (init?.method !== 'PUT') return Promise.resolve(answer(200, view));
			puts++;
			return Promise.resolve(
				puts === 1
					? answer(409, { error: 'conflict', hash: 'b'.repeat(64), current: '...' })
					: answer(200, { changed: ['title'] })
			);
		});
		await mountIt();
		type('[data-testid="edit-title"]', 'Mine');
		await submit();
		const box = document.querySelector('[data-testid="edit-conflict"]')!;
		expect(box.textContent).toContain('changed after you opened it');
		expect(saved).not.toHaveBeenCalled();
		[...box.querySelectorAll('button')].find((b) => b.textContent!.includes('over it'))!.click();
		await settle();
		expect(sent()).toEqual({ title: 'Mine', hash: 'b'.repeat(64) });
		expect(saved).toHaveBeenCalledWith(['title']);
	});

	it('says why an item cannot be edited', async () => {
		api.mockResolvedValue(
			answer(200, {
				...view,
				editable: false,
				reason: 'S-0007 is done; a closed item is not edited'
			})
		);
		await mountIt();
		expect(document.body.textContent).toContain('a closed item is not edited');
		expect(document.querySelector('form')).toBeNull();
	});

	// S-0130: a story's after: is shown and sent as a list; emptied, it is sent empty and removed
	it('edits the stories a story waits for', async () => {
		api.mockImplementation((_url: string, init?: { method?: string }) =>
			Promise.resolve(
				init?.method === 'PUT'
					? answer(200, { changed: ['after'] })
					: answer(200, { ...view, after: ['S-0005'] })
			)
		);
		await mountIt();
		const field = document.querySelector<HTMLInputElement>('[data-testid="edit-after"]')!;
		expect(field.value).toBe('S-0005');
		expect(document.body.textContent).toContain('held, until each of these is done');
		type('[data-testid="edit-after"]', 'S-0005, S-0006');
		await submit();
		expect(sent()).toEqual({ after: ['S-0005', 'S-0006'], hash: view.hash });
		type('[data-testid="edit-after"]', '');
		await submit();
		expect(sent()).toEqual({ after: [], hash: view.hash });
	});

	it('has no after field for an epic, and sends none for a story whose flai does not know it', async () => {
		api.mockImplementation((_url: string, init?: { method?: string }) =>
			Promise.resolve(
				init?.method === 'PUT' ? answer(200, { changed: ['title'] }) : answer(200, view)
			)
		);
		await mountIt();
		type('[data-testid="edit-title"]', 'Renamed');
		await submit();
		expect(sent()).toEqual({ title: 'Renamed', hash: view.hash });
		unmount(c!);
		api.mockResolvedValue(answer(200, { ...view, type: 'epic', parent: undefined }));
		await mountIt();
		expect(document.querySelector('[data-testid="edit-after"]')).toBeNull();
	});

	// S-0135: a story's or epic's topics are shown next to its tags and sent as a list; emptied,
	// they are sent empty and removed
	it('edits the topics of a story and of an epic', async () => {
		api.mockImplementation((_url: string, init?: { method?: string }) =>
			Promise.resolve(
				init?.method === 'PUT'
					? answer(200, { changed: ['topics'] })
					: answer(200, { ...view, topics: ['logging'] })
			)
		);
		await mountIt();
		const field = document.querySelector<HTMLInputElement>('[data-testid="edit-topics"]')!;
		expect(field.value).toBe('logging');
		expect(document.body.textContent).toContain('beyond the components its tags and touches reach');
		type('[data-testid="edit-topics"]', 'logging, release');
		await submit();
		expect(sent()).toEqual({ topics: ['logging', 'release'], hash: view.hash });
		type('[data-testid="edit-topics"]', '');
		await submit();
		expect(sent()).toEqual({ topics: [], hash: view.hash });
		unmount(c!);
		api.mockReset();
		api.mockImplementation((_url: string, init?: { method?: string }) =>
			Promise.resolve(
				init?.method === 'PUT'
					? answer(200, { changed: ['topics'] })
					: answer(200, { ...view, type: 'epic', parent: undefined })
			)
		);
		await mountIt();
		type('[data-testid="edit-topics"]', 'release');
		await submit();
		expect(sent()).toEqual({ topics: ['release'], hash: view.hash });
	});

	// S-0103: the story's own agent is shown, and a change replaces it; emptied, it is removed
	it("edits the story's agent and sends it whole, or null when emptied", async () => {
		const withAgent = {
			...view,
			agent: { harness: 'claude-code', model: 'claude-opus-5-5', config: { effort: 'high' } },
			default_agent: { harness: 'claude-code', model: 'claude-opus-5-5' }
		};
		api.mockImplementation((_url: string, init?: { method?: string }) =>
			Promise.resolve(
				init?.method === 'PUT' ? answer(200, { changed: ['agent'] }) : answer(200, withAgent)
			)
		);
		await mountIt();
		const model = document.querySelector<HTMLInputElement>('[data-testid="agent-model"]')!;
		expect(model.value).toBe('claude-opus-5-5');
		expect(document.querySelector<HTMLTextAreaElement>('[data-testid="agent-config"]')!.value).toBe(
			'effort=high'
		);
		type('[data-testid="agent-model"]', 'claude-sonnet-5');
		await submit();
		expect(sent()).toEqual({
			agent: { harness: 'claude-code', model: 'claude-sonnet-5', config: { effort: 'high' } },
			hash: view.hash
		});
		type('[data-testid="agent-harness"]', '');
		type('[data-testid="agent-model"]', '');
		type('[data-testid="agent-config"]', '');
		await submit();
		expect(sent()).toEqual({ agent: null, hash: view.hash });
	});

	// S-1091: a story's sub-agent roles are shown, and buttons remove a role's options or the role
	describe("a story's sub-agent roles", () => {
		const withRoles = {
			...view,
			agent: {
				harness: 'claude-code',
				model: 'claude-opus-5-6',
				roles: {
					explore: { model: 'claude-haiku-5-5', config: { effort: 'medium', max_turns: '9' } },
					verify: { config: { effort: 'low' } },
					plan: { model: 'claude-sonnet-5' }
				}
			}
		};
		const serve = (
			put: { status: number; body: unknown } = { status: 200, body: { changed: ['agent'] } },
			shown: unknown = withRoles
		) =>
			api.mockImplementation((_url: string, init?: { method?: string }) =>
				Promise.resolve(init?.method === 'PUT' ? answer(put.status, put.body) : answer(200, shown))
			);
		const box = () => document.querySelector('[data-testid="agent-roles"]');
		const row = (role: string) => box()!.querySelector(`[data-role="${role}"]`)!;
		const button = (role: string, removes = 'options') =>
			row(role).querySelector<HTMLButtonElement>(`[data-remove="${removes}"]`)!;
		const note = (role: string) => row(role).querySelector('[role="status"]')!.textContent;
		const saveButton = () =>
			document.querySelector<HTMLButtonElement>('[data-testid="edit-save"]')!;
		const press = (role: string, removes = 'options') => {
			button(role, removes).click();
			flushSync();
		};

		it("shows each role with its options, and saves without a role's options, keeping its model", async () => {
			serve();
			await mountIt();
			expect([...box()!.querySelectorAll('li')].map((li) => li.dataset.role)).toEqual([
				'explore',
				'plan',
				'verify'
			]);
			expect(row('plan').textContent).toContain('claude-sonnet-5');
			expect(button('plan')).toBeNull(); // it has no options to remove
			expect(row('explore').querySelector('p')!.textContent).toBe('effort=medium\nmax_turns=9');
			expect(note('explore')).toBe('');
			expect(saveButton().disabled).toBe(true);
			press('explore');
			expect(note('explore')).toBe(
				'Saving removes these options and keeps explore as claude-haiku-5-5.'
			);
			expect(saveButton().disabled).toBe(false);
			await submit();
			expect(sent()).toEqual({
				agent: {
					...withRoles.agent,
					roles: { ...withRoles.agent.roles, explore: { model: 'claude-haiku-5-5' } }
				},
				hash: view.hash
			});
			expect(saved).toHaveBeenCalledWith(['agent']);
		});

		it('drops a role that only held options, and an agent that only held that role', async () => {
			serve();
			await mountIt();
			press('verify');
			expect(note('verify')).toBe(
				'Saving removes verify from this story: it sets nothing but these options.'
			);
			await submit();
			const { explore, plan } = withRoles.agent.roles;
			expect(sent()).toEqual({
				agent: { ...withRoles.agent, roles: { explore, plan } },
				hash: view.hash
			});
			unmount(c!);
			localStorage.clear();
			serve(undefined, { ...view, agent: { roles: { verify: withRoles.agent.roles.verify } } });
			await mountIt();
			press('verify');
			await submit();
			expect(sent()).toEqual({ agent: null, hash: view.hash });
		});

		// a role its harness has no sub-agent for, or on a harness of another type, has no option that
		// could go instead (ADR-0417 § 1)
		it('removes a role whole, whether or not it has options, and undoes it', async () => {
			serve();
			await mountIt();
			const b = button('plan', 'role');
			expect(b.textContent).toBe('Remove plan');
			b.focus();
			press('plan', 'role');
			expect(document.activeElement).toBe(b);
			expect(b.textContent).toBe('Undo removing plan');
			expect(note('plan')).toBe('Saving removes plan from this story.');
			press('plan', 'role');
			expect(note('plan')).toBe('');
			expect(saveButton().disabled).toBe(true);
			press('plan', 'role');
			press('explore');
			press('explore', 'role');
			expect(button('explore')).toBeNull(); // the role goes, its options with it
			expect(note('explore')).toBe('Saving removes explore from this story.');
			await submit();
			expect(sent()).toEqual({
				agent: { ...withRoles.agent, roles: { verify: withRoles.agent.roles.verify } },
				hash: view.hash
			});
		});

		it('shows nothing new for a story whose agent has no roles, or that has no agent', async () => {
			for (const agent of [undefined, { model: 'm' }]) {
				serve(undefined, { ...view, agent });
				await mountIt();
				expect(document.querySelector('[data-testid="agent-fields"]')).not.toBeNull();
				expect(box()).toBeNull();
				unmount(c!);
				c = undefined;
			}
		});

		it('is a button named for its role that keeps the focus, and undoes the removal', async () => {
			serve();
			await mountIt();
			const b = button('explore');
			expect(b.type).toBe('button'); // Enter and Space press it, and it submits nothing
			expect(b.tabIndex).toBe(0);
			expect(b.textContent).toBe("Remove explore's options");
			expect(button('verify').textContent).toBe("Remove verify's options");
			b.focus();
			press('explore');
			expect(document.activeElement).toBe(b);
			expect(b.isConnected).toBe(true);
			expect(b.textContent).toBe("Undo removing explore's options");
			press('explore');
			expect(document.activeElement).toBe(b);
			expect(b.textContent).toBe("Remove explore's options");
			expect(note('explore')).toBe('');
			expect(saveButton().disabled).toBe(true);
			expect(api.mock.calls.some((call) => call[1]?.method === 'PUT')).toBe(false);
		});

		it('keeps the removal and says why when flai refuses the save', async () => {
			const why = 'agent role verify config effort: claude-code takes no options for a role';
			serve({ status: 400, body: { error: why } });
			await mountIt();
			press('explore');
			await submit();
			expect(document.querySelector('[data-testid="edit-error"]')!.textContent!.trim()).toBe(why);
			expect(button('explore').textContent).toBe("Undo removing explore's options");
			expect(saved).not.toHaveBeenCalled();
			// the refused role's options go too, and the next save carries both
			press('verify');
			serve();
			await submit();
			expect(sent().agent.roles).toEqual({
				explore: { model: 'claude-haiku-5-5' },
				plan: { model: 'claude-sonnet-5' }
			});
		});

		it('keeps the removal and says why when the item changed meanwhile, and saves it over', async () => {
			serve({ status: 409, body: { error: 'conflict', hash: 'b'.repeat(64) } });
			await mountIt();
			press('explore');
			await submit();
			const said = document.querySelector('[data-testid="edit-conflict"]')!;
			expect(said.textContent).toContain('changed after you opened it');
			expect(button('explore').textContent).toBe("Undo removing explore's options");
			expect(saved).not.toHaveBeenCalled();
			serve();
			[...said.querySelectorAll('button')].find((b) => b.textContent!.includes('over it'))!.click();
			await settle();
			expect(sent().hash).toBe('b'.repeat(64));
			expect(sent().agent.roles.explore).toEqual({ model: 'claude-haiku-5-5' });
		});

		it('keeps the removal across a remount, and meets the conflict when the options changed', async () => {
			serve();
			await mountIt();
			press('explore');
			unmount(c!);
			const roles = {
				...withRoles.agent.roles,
				explore: { model: 'claude-haiku-5-5', config: { effort: 'high' } }
			};
			serve(undefined, {
				...withRoles,
				agent: { ...withRoles.agent, roles },
				hash: 'b'.repeat(64)
			});
			await mountIt();
			expect(document.querySelector('[data-testid="edit-restored"]')).not.toBeNull();
			expect(button('explore').textContent).toBe("Undo removing explore's options");
			expect(button('verify').textContent).toBe("Remove verify's options");
			await submit();
			expect(sent().hash).toBe(view.hash);
		});
	});

	// S-0204: an epic's or story's cost of delay inputs in a closed panel; a save sends the changed
	// inputs, an emptied one as "", and never the planner's value
	describe('the cost of delay panel', () => {
		const planned = {
			...view,
			cost_of_delay: {
				inputs: { revenue_per_week: 1200, penalty_per_week: 300, time_lost_per_cycle: '6h' },
				value: 900,
				by: 'alex',
				at: '2026-10-01T09:00:00Z'
			},
			currency: 'EUR'
		};
		const panel = () => document.querySelector<HTMLDetailsElement>('[data-testid="cod-panel"]');

		it('is closed, says the inputs, and sends only those changed', async () => {
			api.mockImplementation((_url: string, init?: { method?: string }) =>
				Promise.resolve(
					init?.method === 'PUT'
						? answer(200, { changed: ['cost_of_delay'] })
						: answer(200, planned)
				)
			);
			await mountIt();
			expect(panel()!.open).toBe(false);
			expect(document.querySelector('[data-testid="cod-summary"]')!.textContent).toBe(
				'revenue 1,200 EUR/week · penalty 300 EUR/week · 6h lost per cycle'
			);
			expect(document.querySelector<HTMLInputElement>('[data-testid="cod-revenue"]')!.value).toBe(
				'1200'
			);
			const save = document.querySelector<HTMLButtonElement>('[data-testid="edit-save"]')!;
			expect(save.disabled).toBe(true);
			type('[data-testid="cod-revenue"]', '1500');
			expect(save.disabled).toBe(false);
			await submit();
			expect(sent()).toEqual({ cost_of_delay: { revenue_per_week: '1500' }, hash: view.hash });
		});

		it('clears every input as "" and leaves the value', async () => {
			api.mockImplementation((_url: string, init?: { method?: string }) =>
				Promise.resolve(
					init?.method === 'PUT'
						? answer(200, { changed: ['cost_of_delay'] })
						: answer(200, planned)
				)
			);
			await mountIt();
			type('[data-testid="cod-revenue"]', '');
			type('[data-testid="cod-penalty"]', '');
			type('[data-testid="cod-time-lost"]', '');
			await submit();
			expect(sent()).toEqual({
				cost_of_delay: { revenue_per_week: '', penalty_per_week: '', time_lost_per_cycle: '' },
				hash: view.hash
			});
		});

		it('is on an epic in USD when the view names no currency, and not on a task', async () => {
			api.mockImplementation((_url: string, init?: { method?: string }) =>
				Promise.resolve(
					init?.method === 'PUT'
						? answer(200, { changed: ['cost_of_delay'] })
						: answer(200, { ...view, type: 'epic', parent: undefined })
				)
			);
			await mountIt();
			expect(panel()!.textContent).toContain('revenue per week, USD');
			expect(document.querySelector('[data-testid="cod-summary"]')).toBeNull();
			type('[data-testid="cod-time-lost"]', '1h30m');
			await submit();
			expect(sent()).toEqual({
				cost_of_delay: { time_lost_per_cycle: '1h30m' },
				hash: view.hash
			});
			unmount(c!);
			api.mockReset();
			api.mockResolvedValue(answer(200, { ...view, id: 'T-0001', type: 'task' }));
			await mountIt();
			expect(document.querySelector('[data-testid="item-editor"]')).not.toBeNull();
			expect(panel()).toBeNull();
		});
	});

	// S-0201: a draft story says it cannot go to ready and is finalized from the form
	describe('a draft story', () => {
		const draft = { ...view, status: 'backlog', draft: true };
		const finalized = { ...view, status: 'backlog', draft: false, hash: 'c'.repeat(64) };
		const box = () => document.querySelector('[data-testid="editor-draft"]');
		const finalizeIt = async () => {
			document.querySelector<HTMLButtonElement>('[data-testid="editor-finalize"]')!.click();
			await settle();
		};

		it('is warned about with a Finalize button, and no other item is', async () => {
			api.mockResolvedValue(answer(200, draft));
			await mountIt();
			expect(box()!.textContent).toContain('cannot be moved to ready until you finalize it');
			expect(document.querySelector('[data-testid="editor-finalize"]')).not.toBeNull();
			unmount(c!);
			api.mockResolvedValue(answer(200, { ...view, draft: false }));
			await mountIt();
			expect(box()).toBeNull();
			unmount(c!);
			api.mockResolvedValue(answer(200, view));
			await mountIt();
			expect(box()).toBeNull();
			unmount(c!);
			api.mockResolvedValue(answer(200, { ...draft, type: 'epic', parent: undefined }));
			await mountIt();
			expect(box()).toBeNull();
			expect(document.querySelector('[data-testid="editor-finalize"]')).toBeNull();
		});

		it('is finalized in place, keeping what is typed, and a save carries the new hash', async () => {
			let shown = draft;
			api.mockImplementation((_url: string, init?: { method?: string }) => {
				if (init?.method === 'POST') {
					shown = finalized;
					return Promise.resolve(answer(200, { id: 'S-0007' }));
				}
				if (init?.method === 'PUT') return Promise.resolve(answer(200, { changed: ['title'] }));
				return Promise.resolve(answer(200, shown));
			});
			await mountIt();
			type('[data-testid="edit-title"]', 'Typed before finalizing');
			await finalizeIt();
			expect(api).toHaveBeenCalledWith(
				'/api/items/S-0007/finalize',
				expect.objectContaining({ method: 'POST' })
			);
			expect(box()).toBeNull();
			expect(document.querySelector('[data-testid="edit-error"]')).toBeNull();
			expect(document.querySelector<HTMLInputElement>('[data-testid="edit-title"]')!.value).toBe(
				'Typed before finalizing'
			);
			expect(saved).not.toHaveBeenCalled();
			await submit();
			expect(sent()).toEqual({ title: 'Typed before finalizing', hash: finalized.hash });
		});

		it('keeps the old hash when its words changed meanwhile, so the save reports the conflict', async () => {
			let shown = draft;
			api.mockImplementation((_url: string, init?: { method?: string }) => {
				if (init?.method === 'POST') {
					shown = { ...finalized, title: 'Renamed by an agent' };
					return Promise.resolve(answer(200, { id: 'S-0007' }));
				}
				if (init?.method === 'PUT') return Promise.resolve(answer(200, { changed: ['body'] }));
				return Promise.resolve(answer(200, shown));
			});
			await mountIt();
			await finalizeIt();
			expect(box()).toBeNull();
			type('[data-testid="edit-body"]', '## Goal\ny\n');
			await submit();
			expect(sent().hash).toBe(view.hash);
		});

		it('shows a refusal as an error and stays a draft', async () => {
			api.mockImplementation((_url: string, init?: { method?: string }) =>
				Promise.resolve(
					init?.method === 'POST'
						? answer(400, { error: 'S-0007 is not a draft' })
						: answer(200, draft)
				)
			);
			await mountIt();
			await finalizeIt();
			expect(document.querySelector('[data-testid="edit-error"]')!.textContent).toContain(
				'S-0007 is not a draft'
			);
			expect(box()).not.toBeNull();
		});
	});

	// S-0871: what is typed and not saved is kept in the browser and laid over the next read
	describe('kept edits', () => {
		const field = (testid: string) =>
			document.querySelector<HTMLInputElement | HTMLTextAreaElement>(`[data-testid="${testid}"]`)!
				.value;
		const notice = () => document.querySelector('[data-testid="edit-restored"]');
		// The item as the server has it, which a case changes between mounts.
		let shown: typeof view;
		const serveIt = () =>
			api.mockImplementation((_url: string, init?: { method?: string }) =>
				Promise.resolve(
					init?.method === 'PUT' ? answer(200, { changed: ['title'] }) : answer(200, shown)
				)
			);
		const remount = async () => {
			unmount(c!);
			c = undefined;
			await mountIt();
		};

		it('keeps an edit across an unmount and a remount, and an untouched field takes the new read', async () => {
			shown = view;
			serveIt();
			await mountIt();
			expect(notice()).toBeNull();
			type('[data-testid="edit-title"]', 'Typed, not saved');
			shown = { ...view, body: '## Goal\nchanged by an agent\n', hash: 'b'.repeat(64) };
			await remount();
			expect(field('edit-title')).toBe('Typed, not saved');
			expect(field('edit-body')).toBe(shown.body);
			expect(notice()!.textContent).toContain('Unsaved edits from earlier are restored');
			await submit();
			expect(sent()).toEqual({ title: 'Typed, not saved', hash: 'b'.repeat(64) });
		});

		it('saves with the hash the edits were made on when the new read changed the same field', async () => {
			shown = view;
			serveIt();
			await mountIt();
			type('[data-testid="edit-title"]', 'Mine');
			shown = { ...view, title: 'Theirs', hash: 'b'.repeat(64) };
			await remount();
			expect(field('edit-title')).toBe('Mine');
			// and again, so that a second reload still meets the conflict
			await remount();
			expect(field('edit-title')).toBe('Mine');
			await submit();
			expect(sent()).toEqual({ title: 'Mine', hash: view.hash });
		});

		it('drops the edits once they are saved', async () => {
			shown = view;
			serveIt();
			await mountIt();
			type('[data-testid="edit-title"]', 'Saved');
			await submit();
			expect(saved).toHaveBeenCalledWith(['title']);
			await remount();
			expect(field('edit-title')).toBe(view.title);
			expect(notice()).toBeNull();
		});

		it('drops the edits on Cancel and on the notice’s Discard', async () => {
			shown = view;
			serveIt();
			await mountIt();
			type('[data-testid="edit-title"]', 'Cancelled');
			[...document.querySelectorAll('button')].find((b) => b.textContent === 'Cancel')!.click();
			expect(cancelled).toHaveBeenCalled();
			await remount();
			expect(field('edit-title')).toBe(view.title);
			type('[data-testid="edit-title"]', 'Discarded');
			await remount();
			expect(field('edit-title')).toBe('Discarded');
			document.querySelector<HTMLButtonElement>('[data-testid="edit-discard"]')!.click();
			await settle();
			expect(field('edit-title')).toBe(view.title);
			expect(notice()).toBeNull();
			await remount();
			expect(field('edit-title')).toBe(view.title);
		});
	});

	describe('the IDs flai names (S-1084)', () => {
		const serve = (put: { status: number; body: unknown }) =>
			api.mockImplementation((_url: string, init?: { method?: string }) =>
				Promise.resolve(init?.method === 'PUT' ? answer(put.status, put.body) : answer(200, view))
			);
		const box = () => document.querySelector('[data-testid="edit-error"]')!;

		it("links them in a refused save and in a finding's message, in a new tab, and keeps the text", async () => {
			const finding = { path: view.path, line: 1, level: 'error', rule: 'story.after' };
			serve({
				status: 422,
				body: {
					error: 'S-0042 refuses this change',
					findings: [
						{ ...finding, message: 'waits for S-0042, which is cancelled' },
						{ ...finding, message: 'needs a criterion' }
					]
				}
			});
			await mountIt();
			type('[data-testid="edit-title"]', 'Mine');
			await submit();
			expect(box().querySelector('p')!.textContent).toBe('S-0042 refuses this change');
			expect(leads(box().querySelector('p')!)).toEqual([STORY]);
			const [named, plain] = [...box().querySelectorAll('li')];
			// the ID in the path is no link
			expect(named.textContent).toBe(
				`${view.path}:1: error: story.after: waits for S-0042, which is cancelled`
			);
			expect(leads(named)).toEqual([STORY]);
			expect(plain.textContent).toBe(`${view.path}:1: error: story.after: needs a criterion`);
			expect(leads(plain)).toEqual([]);
			expect(document.querySelector<HTMLInputElement>('[data-testid="edit-title"]')!.value).toBe(
				'Mine'
			);
		});

		it('draws a refusal with no findings and no ID as before, with no link', async () => {
			serve({ status: 400, body: { error: 'the title is taken' } });
			await mountIt();
			type('[data-testid="edit-title"]', 'Mine');
			await submit();
			expect(box().textContent!.trim()).toBe('the title is taken');
			expect(box().querySelector('ul')).toBeNull();
			expect(box().querySelector('a')).toBeNull();
		});

		it('links them in why the item could not be read', async () => {
			api.mockResolvedValue(answer(500, { error: 'S-0042 holds the lock' }));
			await mountIt();
			const alert = document.querySelector('[role="alert"]')!;
			expect(alert.textContent!.trim()).toBe('S-0042 holds the lock');
			expect(leads(alert)).toEqual([STORY]);
		});

		it('links them in why the item cannot be edited, beside its back button', async () => {
			api.mockResolvedValue(
				answer(200, { ...view, editable: false, reason: 'S-0042 replaced this one' })
			);
			await mountIt();
			const status = document.querySelector('[role="status"]')!;
			expect(status.textContent!.replace(/\s+/g, ' ').trim()).toBe('S-0042 replaced this one back');
			expect(leads(status)).toEqual([STORY]);
		});
	});
});
