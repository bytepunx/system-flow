import { afterEach, describe, expect, it, vi } from 'vitest';
import { flushSync, mount, unmount, type ComponentProps } from 'svelte';
import AgentDot from './AgentDot.svelte';

type Props = ComponentProps<typeof AgentDot>;

const run = {
	story: 'S-0874',
	harness: 'claude-code',
	model: 'claude-opus-4-5',
	command: 'claude',
	agent: 'agent-S-0874',
	started: '2026-12-05T20:00:00Z'
};
const planner = {
	name: 'planner',
	indicator: { hue: 'blue', icon: 'brain', label: 'planning' },
	run: { ...run, item: 'S-0874' }
};

function render(props: Props) {
	const component = mount(AgentDot, { target: document.body, props });
	flushSync();
	return component;
}
const dots = () => [...document.querySelectorAll<HTMLElement>('[data-testid="agent-dot"]')];

describe('AgentDot (S-0874)', () => {
	let component: ReturnType<typeof render> | undefined;
	afterEach(() => {
		if (component) unmount(component);
		component = undefined;
		document.body.innerHTML = '';
	});

	it('draws each indicator as a round dot in em, its icon centred inside it', () => {
		component = render({ activity: { state: 'working', run }, roles: [planner] });
		const row = document.querySelector<HTMLElement>('[data-testid="agent-indicators"]')!;
		expect(row.className).toContain('inline-flex');
		expect(dots().map((d) => d.dataset.indicator)).toEqual(['implementing', 'role:planner']);
		for (const dot of dots()) {
			for (const c of [
				'inline-flex',
				'items-center',
				'justify-center',
				'rounded-full',
				'size-[1.7em]',
				'shrink-0'
			])
				expect(dot.classList.contains(c), c).toBe(true);
			const icon = dot.querySelector('svg')!;
			expect(icon.getAttribute('class')).toContain('size-[1em]');
			expect(icon.getAttribute('class')).toContain('[stroke-width:2.5]');
			expect(icon.getAttribute('aria-hidden')).toBe('true');
			expect(dot.children).toHaveLength(1);
		}
		const [own, role] = dots();
		expect(own.className).toContain('bg-dot-green');
		expect(own.className).toContain('text-on-dot-green');
		expect(role.className).toContain('bg-dot-blue');
		expect(role.className).toContain('text-on-dot-blue');
	});

	it('names each dot as an image, the agent’s by its activity line, with its state', () => {
		component = render({ activity: { state: 'working', run }, roles: [planner] });
		const [own, role] = dots();
		expect(own.getAttribute('role')).toBe('img');
		expect(own.getAttribute('aria-label')).toBe('agent working (claude-code, claude-opus-4-5)');
		expect(own.title).toBe(own.getAttribute('aria-label'));
		expect(own.dataset.state).toBe('working');
		expect(role.getAttribute('aria-label')).toBe(
			'planning: the planner (claude-code, claude-opus-4-5)'
		);
		expect(role.dataset.state).toBeUndefined();
	});

	it('pulses only an agent at work, and only under motion-safe', () => {
		component = render({ activity: { state: 'working', run } });
		expect(dots()[0].className).toContain('motion-safe:animate-pulse');
		expect(dots()[0].className).not.toMatch(/(^|\s)animate-pulse/);
		unmount(component);
		component = render({ activity: { state: 'waiting', thread: 'TH-0001', run } });
		expect(dots()[0].dataset.indicator).toBe('asking');
		expect(dots()[0].className).toContain('bg-dot-orange');
		expect(dots()[0].className).not.toContain('animate-pulse');
	});

	it('shows closing-out in place of implementing, and nothing for an agent that finished', () => {
		component = render({
			activity: { state: 'working', run },
			closeout: { job: 'J-0001', tier: 'vitest' }
		});
		expect(dots().map((d) => d.dataset.indicator)).toEqual(['closing-out']);
		unmount(component);
		component = render({ activity: { state: 'worked', run } });
		expect(document.querySelector('[data-testid="agent-indicators"]')).toBeNull();
	});

	// ADR-0357 §3
	it('draws a story’s deploy and its checks run as pulsing blue dots, titled with step and time', () => {
		vi.spyOn(Date, 'now').mockReturnValue(Date.parse('2026-12-09T10:03:00Z'));
		component = render({
			deploy: { step: 'build-web', started: '2026-12-09T10:00:00Z' },
			checks: { step: 'vitest', started: '2026-12-09T10:02:20Z' }
		});
		vi.restoreAllMocks();
		const [deploying, checking] = dots();
		expect(dots().map((d) => d.dataset.indicator)).toEqual(['deploying', 'checking']);
		for (const dot of [deploying, checking]) {
			expect(dot.className).toContain('bg-dot-blue');
			expect(dot.className).toContain('motion-safe:animate-pulse');
			expect(dot.getAttribute('role')).toBe('img');
			expect(dot.title).toBe(dot.getAttribute('aria-label'));
		}
		expect(deploying.querySelector('svg')!.getAttribute('class')).toContain('lucide-ship-wheel');
		expect(checking.querySelector('svg')!.getAttribute('class')).toContain('lucide-list-checks');
		expect(deploying.title).toBe('deploying: build-web, 3m');
		expect(checking.title).toBe('running checks: vitest, 40s');
	});

	it('draws a hue or an icon it does not know grey, with the bot', () => {
		component = render({
			roles: [{ ...planner, indicator: { hue: 'teal', icon: 'telescope', label: 'scouting' } }]
		});
		const [dot] = dots();
		expect(dot.dataset.hue).toBe('grey');
		expect(dot.className).toContain('bg-dot-grey');
		expect(dot.querySelector('svg')!.getAttribute('class')).toContain('lucide-bot');
	});

	it('draws given indicators still and hidden from a screen reader, as decoration', () => {
		component = render({
			indicators: [
				{
					key: 'implementing',
					label: 'implementing',
					hue: 'green',
					icon: 'pencil',
					pulses: true,
					meaning: 'at work'
				}
			],
			decorative: true
		});
		expect(dots()).toEqual([]);
		const dot = document.querySelector<HTMLElement>('[data-testid="legend-dot"]')!;
		expect(dot.getAttribute('aria-hidden')).toBe('true');
		expect(dot.getAttribute('role')).toBeNull();
		expect(dot.className).not.toContain('animate-pulse');
	});
});
