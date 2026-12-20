import { repo, upgradeRequest } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { UpgradeDone } from '$lib/upgrade';
import type { RequestHandler } from './$types';

/**
 * GET /api/upgrade: the project's template upgrade, flai's upgrade.status on the host (S-1019,
 * ADR-0398 §8), asked afresh each time, as { at, newest, newest_ref, newest_why?, template, session }:
 * the version the project is at, the newest the template offers, and the open session with each
 * file's class, status, line counts per class, and block counts per decision, or null. It needs no
 * host action. 501 when the host flai is older than upgrade.status.
 */
export const GET: RequestHandler = () => respond(() => repo().upgradeStatus());

/**
 * POST /api/upgrade { action, ... }: a write of the template upgrade under the template-upgrade host
 * action, then its status, as { action, data, status }, data what flai answered: start { ref?, vars? }
 * opens a session and answers it; approve { paths } or { all: true } approves files as they are on
 * disk and answers { approved }; finish { trailers? } lands it on main and answers its commit;
 * abandon ends it and answers the session ended. A body that is none of these is refused with 400
 * before flai is asked. 403 { error, action, enable } while the action is off; 400 with flai's
 * sentence when it refuses, such as Finish while a file is pending; 501 when the host flai is older.
 */
export const POST: RequestHandler = ({ request }) =>
	respond(async (): Promise<UpgradeDone> => {
		const req = upgradeRequest(await request.json().catch(() => null));
		const r = repo();
		switch (req.action) {
			case 'start': {
				const data = await r.upgradeStart(req.params);
				return { action: req.action, data, status: await r.upgradeStatus() };
			}
			case 'approve': {
				const data = await r.upgradeApprove(req.params);
				return { action: req.action, data, status: await r.upgradeStatus() };
			}
			case 'finish': {
				const data = await r.upgradeFinish(req.params);
				return { action: req.action, data, status: await r.upgradeStatus() };
			}
			case 'abandon': {
				const data = await r.upgradeAbandon();
				return { action: req.action, data, status: await r.upgradeStatus() };
			}
		}
	});
