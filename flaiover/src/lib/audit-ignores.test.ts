import { describe, expect, it } from 'vitest';
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

// S-0925: pnpm-workspace.yaml lists the advisories pnpm audit passes over, each because it does not
// reach flaiover. A reason can stop being true, so each ignored advisory has a check here that
// returns the files that make it reach flaiover. When one fails, fix the advisory and drop the
// ignore rather than the check.
const REACHED_BY: Record<string, () => string[]> = {
	// A denial of service while a remote function's form parses its data (@sveltejs/kit before 3.1.1).
	'GHSA-3r8g-jcqq-3p5j': () =>
		sources('src').filter(
			(path) =>
				/\.remote\.[^/]+$/.test(path) ||
				(path !== SELF && /['"`]\$app\/server['"`]/.test(readFileSync(path, 'utf8')))
		)
};

const SELF = 'src/lib/audit-ignores.test.ts';

function sources(dir: string): string[] {
	return readdirSync(dir, { recursive: true, withFileTypes: true })
		.filter((entry) => entry.isFile() && /\.(ts|js|svelte)$/.test(entry.name))
		.map((entry) => join(entry.parentPath, entry.name).split('\\').join('/'));
}

function ignored(): string[] {
	const settings = readFileSync('pnpm-workspace.yaml', 'utf8');
	return [...settings.matchAll(/^\s*-\s*['"]?(GHSA(?:-\w{4}){3})/gm)].map((match) => match[1]);
}

describe('the advisories pnpm audit ignores', () => {
	it('each have a check that they do not reach flaiover', () => {
		expect(Object.keys(REACHED_BY)).toEqual(expect.arrayContaining(ignored()));
	});

	it.each(ignored())('%s does not reach flaiover', (ghsa) => {
		expect(sources('src').length).toBeGreaterThan(100);
		expect(REACHED_BY[ghsa]?.()).toEqual([]);
	});
});
