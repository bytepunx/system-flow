// S-0595, ADR-0263: the kluster: block's components as the page edits them, a name and its build
// one argument a line, and as settings.manifest takes them, a list of {name, build}.
import { describe, expect, it } from 'vitest';
import {
	DEFAULT_HARNESS,
	HARNESS_TYPES,
	SETTINGS_KINDS,
	SETTINGS_READS,
	allowed,
	componentList,
	componentRows,
	sameComponents,
	type SettingsView
} from './settings';

describe('the components of the kluster: block (S-0595)', () => {
	it('reads the rows from the list the manifest has', () => {
		expect(
			componentRows([
				{ name: 'api', build: ['scripts/build.sh', 'api'] },
				{ name: 'web', build: [] }
			])
		).toEqual([
			{ name: 'api', build: 'scripts/build.sh\napi' },
			{ name: 'web', build: '' }
		]);
	});

	it('reads no rows from what is not a list of components', () => {
		expect(componentRows(undefined)).toEqual([]);
		expect(componentRows('api')).toEqual([]);
		expect(componentRows([1, null, { build: ['x'] }])).toEqual([]);
	});

	it('gives the list the rows say, names trimmed, builds as argument lists', () => {
		expect(
			componentList([
				{ name: ' api ', build: 'scripts/build.sh\n\napi\r\n' },
				{ name: '', build: '' },
				{ name: 'web', build: '' }
			])
		).toEqual([
			{ name: 'api', build: ['scripts/build.sh', 'api'] },
			{ name: 'web', build: [] }
		]);
	});

	it('tells two lists apart by name, build, and order', () => {
		const a = [
			{ name: 'api', build: ['b', 'api'] },
			{ name: 'web', build: ['b', 'web'] }
		];
		expect(
			sameComponents(
				a,
				a.map((c) => ({ ...c, build: [...c.build] }))
			)
		).toBe(true);
		expect(sameComponents(a, [a[1], a[0]])).toBe(false);
		expect(sameComponents(a, [a[0]])).toBe(false);
		expect(sameComponents(a, [a[0], { name: 'web', build: ['b'] }])).toBe(false);
		expect(sameComponents([], [])).toBe(true);
	});
});

describe('the harness change kinds (S-0948)', () => {
	const view: SettingsView = {
		here: true,
		everywhere: false,
		enable: 'flai serve action enable settings',
		enable_everywhere: 'flai serve action enable settings --all-projects'
	};

	it('sends every harness change as harness, and test as a read', () => {
		expect(SETTINGS_KINDS).toContain('harness');
		expect(SETTINGS_READS).toContain('harness_test');
		expect(SETTINGS_KINDS as readonly string[]).not.toContain('harness_test');
	});

	it("gates a harness change on the settings action, every project's when everywhere", () => {
		expect(allowed(view, 'harness')).toEqual({ ok: true, enable: view.enable });
		expect(allowed(view, 'harness', true)).toEqual({ ok: false, enable: view.enable_everywhere });
	});

	it("names flai's harness types and the harness every project lists", () => {
		expect(HARNESS_TYPES).toEqual(['claude-code', 'command', 'container', 'opencode']);
		expect(DEFAULT_HARNESS).toBe('Claude Code (Default)');
	});
});
