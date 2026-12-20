import { repo, upgradeBlockRequest } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { UpgradeBlockDone } from '$lib/upgrade';
import type { RequestHandler } from './$types';

/**
 * POST /api/upgrade/block { path, block, action, text? }: one block of a file of the template upgrade
 * acted on, flai's upgrade.block on the host under the template-upgrade host action (S-1021, S-1022),
 * then the file and the status, as { action, data, file, status }: restore puts back the lines the
 * merge dropped and approve keeps the block as it is on disk, each answering the decision recorded,
 * { path, block, kind, hash, decision, note, by, at }; say { text } adds to the block's conversation
 * and answers { path, block, message, conversation }. A body that is none of these is refused with
 * 400 before flai is asked. 403 { error, action, enable } while the action is off; 400 with flai's
 * sentence when it refuses, such as a block the file does not have; 501 when the host flai is older.
 */
export const POST: RequestHandler = ({ request }) =>
	respond(async (): Promise<UpgradeBlockDone> => {
		const req = upgradeBlockRequest(await request.json().catch(() => null));
		const r = repo();
		const after = async () => ({
			file: await r.upgradeFile(req.path),
			status: await r.upgradeStatus()
		});
		if (req.action === 'say') {
			const data = await r.upgradeBlock(req);
			return { action: req.action, data, ...(await after()) };
		}
		const data = await r.upgradeBlock(req);
		return { action: req.action, data, ...(await after()) };
	});
