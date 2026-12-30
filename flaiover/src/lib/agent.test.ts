import { describe, expect, it } from 'vitest';
import {
	agentFrom,
	agentLine,
	configText,
	parseConfig,
	roleOptions,
	sameAgent,
	withoutOptions,
	type Role
} from './agent';

describe('agent helpers (S-0103)', () => {
	it('reads and writes the config as key=value lines', () => {
		expect(parseConfig('effort=high\n\n max_turns = 50 \n')).toEqual({
			config: { effort: 'high', max_turns: '50' }
		});
		expect(parseConfig('no equals sign')).toEqual({ error: '"no equals sign" is not key=value' });
		expect(configText({ max_turns: '50', effort: 'high' })).toBe('effort=high\nmax_turns=50');
	});
	it('gives an agent only for what is set, and compares by what it says', () => {
		expect(agentFrom(' ', '', {})).toBeUndefined();
		expect(agentFrom('claude-code', '', { effort: 'high' })).toEqual({
			harness: 'claude-code',
			config: { effort: 'high' }
		});
		expect(sameAgent({ model: 'm', config: {} }, { model: 'm' })).toBe(true);
		expect(sameAgent({ model: 'm' }, { model: 'n' })).toBe(false);
		expect(
			agentLine({ harness: 'claude-code', model: 'claude-opus-5-5', config: { effort: 'high' } })
		).toBe('claude-code, claude-opus-5-5, effort=high');
		expect(agentLine(undefined)).toBe('none');
	});
	it('keeps the roles it had, compares them, and shows them (S-0189)', () => {
		const roles = { verify: { model: 'sonnet' }, explore: { model: 'haiku' } };
		const a = agentFrom('claude-code', 'claude-opus-5-5', {}, roles);
		expect(a).toEqual({ harness: 'claude-code', model: 'claude-opus-5-5', roles });
		expect(agentFrom('', '', {}, roles)).toEqual({ roles });
		expect(sameAgent(a, { harness: 'claude-code', model: 'claude-opus-5-5' })).toBe(false);
		expect(sameAgent(a, { ...a, roles: { ...roles, verify: { model: 'opus' } } })).toBe(false);
		expect(
			sameAgent(a, {
				...a,
				roles: { explore: { model: 'haiku' }, verify: { model: 'sonnet', config: {} } }
			})
		).toBe(true);
		expect(agentLine(a)).toBe('claude-code, claude-opus-5-5; explore: haiku; verify: sonnet');
		expect(agentLine({ roles: { verify: { model: 'sonnet' } } })).toBe('default; verify: sonnet');
	});
	it('shows the harness, the model, and the config in one line (ADR-0369)', () => {
		expect(
			agentLine({
				harness: 'claude-code',
				model: 'claude-opus-5-5',
				config: { effort: 'high' },
				roles: { verify: { model: 'sonnet' } }
			})
		).toBe('claude-code, claude-opus-5-5, effort=high; verify: sonnet');
	});

	it('gives the options of the roles that have some, by name in order (S-1091)', () => {
		expect(
			roleOptions({
				verify: { config: { max_turns: '9', effort: 'low' } },
				explore: { model: 'haiku', config: { effort: 'medium' } },
				plan: { model: 'sonnet' },
				review: { model: 'opus', config: {} }
			})
		).toEqual({ explore: 'effort=medium', verify: 'effort=low\nmax_turns=9' });
		expect(roleOptions(undefined)).toEqual({});
	});

	it('removes the options of the roles named, keeps the rest, and drops a role left with nothing (S-1091)', () => {
		const roles: Record<string, Role & { enabled?: boolean }> = {
			explore: { harness: 'claude-code', model: 'haiku', config: { effort: 'medium' } },
			verify: { config: { effort: 'low' } },
			plan: { enabled: false, config: { effort: 'low' } }
		};
		const before = structuredClone(roles);
		const kept = withoutOptions(roles, ['explore', 'verify', 'plan']);
		expect(kept).toEqual({
			explore: { harness: 'claude-code', model: 'haiku' },
			plan: { enabled: false }
		});
		expect(roles).toEqual(before);
		expect(withoutOptions(roles, ['explore'])).toEqual({
			...roles,
			explore: { harness: 'claude-code', model: 'haiku' }
		});
		expect(withoutOptions(roles, [])).toEqual(roles);
		expect(withoutOptions(roles, ['explore'], ['plan', 'explore'])).toEqual({
			verify: roles.verify
		});
		expect(withoutOptions(undefined, ['explore'])).toEqual({});
	});

	it('sees removed role options as a change, and an agent left with nothing as none (S-1091)', () => {
		const a = { model: 'opus', roles: { explore: { config: { effort: 'medium' } } } };
		const next = agentFrom('', 'opus', {}, withoutOptions(a.roles, ['explore']));
		expect(next).toEqual({ model: 'opus' });
		expect(sameAgent(next, a)).toBe(false);
		expect(agentFrom('', '', {}, withoutOptions(a.roles, ['explore']))).toBeUndefined();
	});
});
