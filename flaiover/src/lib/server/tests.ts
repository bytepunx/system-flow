// The project's manual tiers, asked of flai's tests.manual on the host, and a run of one by name,
// flai's test.run with tier under the manual-tests host action (ADR-0391 §6), for the routes under
// /api/tests. Each is asked afresh: a run's record is kept under .flai-cache/tests, which flai does
// not announce.

import { MANUAL_TESTS_ACTION, type ManualTiers, type TestsView, type TierRun } from '$lib/settings';
import { repo, RepoError } from './repo';

// A run by name has no time limit of its own in flai test: the host API's ceiling for test.run.
const RUN_TIMEOUT_MS = 2 * 60 * 60 * 1000;

/** Run fn, a host flai without tests.manual or test.run's tier told to upgrade. */
async function upgraded<T>(what: string, fn: () => Promise<T>): Promise<T> {
	try {
		return await fn();
	} catch (e) {
		if (e instanceof RepoError && e.status === 501)
			throw new RepoError(
				501,
				`the host flai is too old to ${what} (${e.message}): upgrade flai on the host with flai self-upgrade`
			);
		throw e;
	}
}

/** Whether the manual-tests host action is on for the project, project.info's; off when unasked. */
async function manualTestsEnabled(): Promise<boolean> {
	try {
		const info = await repo().ask<{ host_actions?: Record<string, boolean> }>('project.info');
		return info.host_actions?.[MANUAL_TESTS_ACTION] === true;
	} catch {
		return false;
	}
}

/**
 * The manual tiers with their schedules, next times, and last runs, flai's tests.manual, a read
 * whatever the host actions say, with whether the manual-tests host action is on.
 */
export async function testsManual(): Promise<TestsView> {
	const [{ data }, manual_tests_enabled] = await Promise.all([
		upgraded('list the manual tiers', () => repo().run<ManualTiers>('tests.manual')),
		manualTestsEnabled()
	]);
	return {
		tiers: data?.tiers ?? [],
		problems: data?.problems ?? [],
		manual_tests_enabled
	};
}

/**
 * A run of one tier by name in the main checkout, flai's test.run with tier: detached on the host
 * and answered once it ends, passed or failed, as flai test --json gives it.
 */
export async function testRun(tier: string): Promise<TierRun> {
	const { data } = await upgraded('run a tier by name', () =>
		repo().write<TierRun>('test.run', { tier }, { timeoutMs: RUN_TIMEOUT_MS })
	);
	return data;
}

/**
 * The tier POST /api/tests/run names, from its body: a tier's name of letters, digits, _, and -,
 * as test_schedules takes it; anything else is refused with 400 before flai is asked.
 */
export function tierParam(body: unknown): string {
	const tier = (body ?? {}) as { tier?: unknown };
	if (typeof tier.tier !== 'string' || !/^[A-Za-z0-9_-]+$/.test(tier.tier))
		throw new RepoError(
			400,
			`tier must be the name of a manual tier GET /api/tests lists, such as gateway, not ${JSON.stringify(tier.tier ?? null)}`
		);
	return tier.tier;
}
