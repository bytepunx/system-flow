import type { TestsView } from '$lib/settings';
import { testsManual } from '$lib/server/tests';
import { respond } from '$lib/server/respond';
import type { RequestHandler } from './$types';

/**
 * GET /api/tests: the project's manual tiers, flai's tests.manual on the host (ADR-0391 §6), asked
 * afresh each time, as { tiers, problems, manual_tests_enabled }: each tier with its suite, command,
 * schedule, next time, whether a run is under way, and its last run's verdict, start, end, first
 * findings, and log, and whether the manual-tests host action is on (project.info's host_actions).
 * A read, whatever the host actions say; 501 when the host flai is older than tests.manual.
 */
export const GET: RequestHandler = () => respond((): Promise<TestsView> => testsManual());
