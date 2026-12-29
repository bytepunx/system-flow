// S-1036: a refusal read from the body the dashboard's API routes answer, with flai's sentence that
// gives the enable command taken out of its message, and which of its four cases it draws.
import { describe, expect, it } from 'vitest';
import type { Action } from './actions';
import {
	refusalCase,
	refusalFrom,
	refusalOf,
	refusalParts,
	refusalSaid,
	startsAgentOf,
	withoutCommand,
	withoutSteps
} from './refusal';
import { SHELL_GUIDE } from './shellstep';

const SHELL_ONLY = ['settings', 'auto-approve', 'auto-upgrade', 'auto-publish'];

const turnOn: Action = {
	method: 'settings.action',
	params: { action: 'kluster', on: true },
	label: 'Turn on kluster',
	follow: { kind: 'answer' },
	host_action: 'settings',
	enabled: true
};

/** flai's refusal of a host action that is off for the project (hostapi notEnabled). */
const offMessage =
	'the host action "kluster" is not enabled for this project. On the host, in the project, run: flai serve enable kluster';

describe('withoutCommand', () => {
	it("takes out flai's sentence that gives the command, keeping the rest with its full stop", () => {
		expect(withoutCommand(offMessage, 'flai serve enable kluster')).toBe(
			'the host action "kluster" is not enabled for this project.'
		);
	});
	it('takes out the command for every project', () => {
		expect(
			withoutCommand(
				'this setting is kept for every project on the host, so the host action "assistant" must be enabled for every project. On the host run: flai serve enable assistant --all-projects',
				'flai serve enable assistant --all-projects'
			)
		).toBe(
			'this setting is kept for every project on the host, so the host action "assistant" must be enabled for every project.'
		);
	});
	it('takes out a sentence with a flai serve enable command when no enable is given', () => {
		expect(
			withoutCommand(
				"The settings host action is off for this project, so the dashboard may not change the assistant's prompt. Run flai serve enable settings on the host, in the project."
			)
		).toBe(
			"The settings host action is off for this project, so the dashboard may not change the assistant's prompt."
		);
		expect(withoutCommand('Not allowed. On the host run: something else')).toBe('Not allowed.');
	});
	it('ends a message that keeps no full stop in one, and leaves a message without a command whole', () => {
		expect(withoutCommand('  flai refused the merge  ')).toBe('flai refused the merge.');
		expect(withoutCommand('flai 1.2.1 refused it. Try again!')).toBe(
			'flai 1.2.1 refused it. Try again!'
		);
	});
	it('gives nothing when the message is only the command', () => {
		expect(withoutCommand('On the host run: flai serve enable x', 'flai serve enable x')).toBe('');
		expect(withoutCommand('')).toBe('');
	});
});

describe('refusalOf', () => {
	it("reads a refusal's message without the command, its actions, and its host action", () => {
		expect(
			refusalOf({
				error: offMessage,
				action: 'kluster',
				enable: 'flai serve enable kluster',
				actions: [turnOn, { label: 'not an action' }],
				project: { name: 'p', key: 'p' }
			})
		).toEqual({
			message: 'the host action "kluster" is not enabled for this project.',
			actions: [turnOn],
			action: 'kluster',
			enable: 'flai serve enable kluster'
		});
	});
	it('reads the reason, ending in its full stop, the guide, and hostwide', () => {
		expect(
			refusalOf({
				error: 'the host action "settings" is not enabled for this project.',
				action: 'settings',
				reason: 'It is your consent',
				guide: SHELL_GUIDE,
				hostwide: true
			})
		).toEqual({
			message: 'the host action "settings" is not enabled for this project.',
			actions: [],
			action: 'settings',
			reason: 'It is your consent.',
			guide: SHELL_GUIDE,
			hostwide: true
		});
	});
	it('takes the host action from the enable command when the body does not name it', () => {
		expect(refusalOf({ error: 'Off.', enable: 'flai serve enable settings' }).action).toBe(
			'settings'
		);
	});
	it('takes the fallback as the message when the body has no error, or is not an object', () => {
		expect(refusalOf({}, 'Forbidden')).toEqual({ message: 'Forbidden.', actions: [] });
		for (const body of [null, undefined, 'error', 403, [{ error: 'x' }]])
			expect(refusalOf(body, 'Forbidden')).toEqual({ message: 'Forbidden.', actions: [] });
		expect(refusalOf(null)).toEqual({ message: '', actions: [] });
	});
	it('keeps no field that is not a string, and hostwide only when true', () => {
		expect(
			refusalOf({ error: 'No.', action: 3, enable: '', reason: null, guide: {}, hostwide: 'yes' })
		).toEqual({ message: 'No.', actions: [] });
	});
});

describe('refusalFrom', () => {
	it("reads a response's JSON body", async () => {
		const r = new Response(JSON.stringify({ error: offMessage, action: 'kluster' }), {
			status: 403,
			statusText: 'Forbidden'
		});
		expect(await refusalFrom(r)).toEqual({
			message: 'the host action "kluster" is not enabled for this project.',
			actions: [],
			action: 'kluster'
		});
	});
	it('takes the fallback, else the status text, else the status, for a body that is not JSON', async () => {
		expect(await refusalFrom(new Response('<html>', { status: 502 }), 'Not merged')).toEqual({
			message: 'Not merged.',
			actions: []
		});
		expect(
			await refusalFrom(new Response('', { status: 503, statusText: 'Service Unavailable' }))
		).toEqual({ message: 'Service Unavailable.', actions: [] });
		expect(await refusalFrom(new Response('', { status: 500 }))).toEqual({
			message: 'HTTP 500.',
			actions: []
		});
	});
});

describe('refusalCase', () => {
	const off = refusalOf({
		error: offMessage,
		action: 'kluster',
		enable: 'flai serve enable kluster'
	});
	it('draws the actions of a refusal that has any', () => {
		expect(refusalCase({ ...off, actions: [turnOn] }, SHELL_ONLY)).toBe('actions');
	});
	it("draws Upgrade flai for an older flai's refusal with only enable", () => {
		expect(refusalCase(off, SHELL_ONLY)).toBe('upgrade');
	});
	it('draws shell-only for a host action turned on only in a shell, or a refusal that names the guide', () => {
		expect(
			refusalCase(
				refusalOf({ action: 'settings', enable: 'flai serve enable settings' }),
				SHELL_ONLY
			)
		).toBe('shell-only');
		expect(refusalCase(refusalOf({ enable: 'flai serve enable auto-publish' }), SHELL_ONLY)).toBe(
			'shell-only'
		);
		expect(refusalCase({ ...off, guide: SHELL_GUIDE }, SHELL_ONLY)).toBe('shell-only');
		expect(
			refusalCase(
				refusalOf({ error: 'The key is unset.', reason: 'Why.', guide: SHELL_GUIDE }),
				SHELL_ONLY
			)
		).toBe('shell-only');
	});
	it('draws the actions of a refusal that names the guide too', () => {
		expect(
			refusalCase(
				refusalOf({ error: 'No.', actions: [turnOn], reason: 'Why.', guide: SHELL_GUIDE }),
				SHELL_ONLY
			)
		).toBe('actions');
	});
	it("takes a reason with no guide as flai's own words, not a step kept to a shell", () => {
		expect(refusalCase(refusalOf({ error: 'No.', reason: 'main moved' }), SHELL_ONLY)).toBe(
			'plain'
		);
		expect(refusalCase({ ...off, reason: 'Why.' }, SHELL_ONLY)).toBe('upgrade');
	});
	it('draws the message alone otherwise', () => {
		expect(refusalCase(refusalOf({ error: 'Merge refused.' }), SHELL_ONLY)).toBe('plain');
		expect(refusalCase(refusalOf({ error: 'Off.', action: 'kluster' }), SHELL_ONLY)).toBe('plain');
	});
});

describe('refusalParts', () => {
	it("keeps flai's words as they came when the message is all there is", () => {
		expect(refusalParts({ error: 'no room, see /settings/harnesses' }, 'failed', [])).toEqual({
			message: 'no room, see /settings/harnesses'
		});
		for (const body of [null, undefined, {}, 'text', []]) {
			expect(refusalParts(body, 'failed', [])).toEqual({ message: 'failed' });
		}
	});

	it('gives the refusal without its message to draw under the words', () => {
		const body = {
			error: 'agent is off. On the host, run: flai serve enable agent',
			action: 'agent',
			enable: 'flai serve enable agent'
		};
		expect(refusalParts(body, 'failed', [])).toEqual({
			message: 'agent is off.',
			rest: { ...refusalOf(body), message: '' }
		});
		expect(refusalParts({ error: 'KEY is unset', guide: 'g.md#h' }, 'failed', []).rest).toEqual({
			message: '',
			actions: [],
			guide: 'g.md#h'
		});
	});
});

// S-1072: one step has one button.
describe('withoutSteps', () => {
	const guide = 'docs/operators/index.md#what-you-still-do-in-a-shell';
	const act = (method: string, id = 'S-0001') => ({
		method,
		params: { id },
		label: method,
		follow: { kind: 'answer' as const }
	});
	const [start, other] = [act('agent.start'), act('settings.agent')];
	const rest = (more: object) => ({ message: '', actions: [start, other], ...more });
	const starts = (a: Action) => startsAgentOf(a, 'S-0001');

	it('gives a refusal none of whose steps has a button as it came', () => {
		const r = rest({ guide });
		expect(withoutSteps(r, () => false, [])).toBe(r);
		expect(withoutSteps(undefined, () => true, [])).toBeUndefined();
	});

	it('leaves out the steps that have one, and says another way stays in a shell', () => {
		expect(withoutSteps(rest({ guide }), starts, [])).toEqual({
			message: '',
			actions: [other],
			guide,
			another: true
		});
		expect(withoutSteps(rest({ guide }), () => true, [])).toEqual({
			message: '',
			actions: [],
			guide,
			another: true
		});
	});

	it('gives nothing when no more is left, Upgrade flai among it', () => {
		expect(withoutSteps(rest({}), () => true, [])).toBeUndefined();
		const off = rest({ action: 'agent', enable: 'flai serve enable agent' });
		expect(withoutSteps(off, () => true, [])).toBeUndefined();
	});

	it('takes a start and a restart of the story for one step, and no other story', () => {
		expect(startsAgentOf(act('agent.restart'), 'S-0001')).toBe(true);
		expect(startsAgentOf(act('agent.start', 'S-0002'), 'S-0001')).toBe(false);
		expect(startsAgentOf(other, 'S-0001')).toBe(false);
	});
});

// I-0562: a page that says each answer of flai's in one line.
describe('refusalSaid', () => {
	const guide = 'docs/operators/index.md#what-you-still-do-in-a-shell';

	it('says refused with the message, and gives what resolves it apart', () => {
		expect(refusalSaid({ error: 'no key', reason: 'why', guide }, 'Bad', [])).toEqual({
			text: 'refused: no key.',
			rest: { message: '', actions: [], reason: 'why.', guide }
		});
	});

	it("says flai's words alone when nothing resolves it, and the fallback with no body", () => {
		expect(refusalSaid({ error: 'S-0001 is done' }, 'Bad', [])).toEqual({
			text: 'refused: S-0001 is done'
		});
		expect(refusalSaid(null, 'Bad Gateway', [])).toEqual({ text: 'refused: Bad Gateway' });
	});

	it('says refused alone when every sentence of the message gave the command', () => {
		const body = {
			error: 'Run flai serve enable plan.',
			action: 'plan',
			enable: 'flai serve enable plan'
		};
		expect(refusalSaid(body, 'Bad', []).text).toBe('refused');
	});
});
