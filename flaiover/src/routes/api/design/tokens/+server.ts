import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import { newerFlai } from '$lib/server/upgrade';
import type { RequestHandler } from './$types';

const READ = 'read the design token file';
const SAVE = 'save the design token file';

/** The token file's repository path as design.get names it; 404 when the project has none. */
async function tokenPath(): Promise<string> {
	const design = await newerFlai(READ, 'design.get', () => repo().designSystem());
	if (!design.exists)
		throw new RepoError(
			404,
			design.no_token_file || `there is no design token file at ${design.path}`
		);
	return design.path;
}

/**
 * GET /api/design/tokens: the design token file, raw, through flai's file.get on the host (ADR-0147,
 * S-0383), at the path design.get names: { path, content, hash }, hash its SHA-256. Asked afresh each
 * time. 404 when the project has no token file; 501 { error, needs_flai } when the host flai is older
 * than design.get or file.get (S-1038).
 */
export const GET: RequestHandler = () =>
	respond(async () => {
		const path = await tokenPath();
		return newerFlai(READ, 'file.get', () => repo().file(path));
	});

type SaveBody = { path?: unknown; content?: unknown; hash?: unknown; message?: unknown };

/**
 * PUT /api/design/tokens { path, content, hash, message? }: flai's file.save on the host, on the main
 * checkout, the content as data (ADR-0147, S-0383); only the token file design.get names, else 400.
 * 409 { error, current, hash, diff } when the file changed since it was loaded; 422 { error, findings }
 * when flai refuses the content, such as a design.tokens finding; 501 { error, needs_flai } when the
 * host flai is older than design.get or file.save (S-1038). flai holds the rules; this handler passes
 * through.
 */
export const PUT: RequestHandler = ({ request }) =>
	respond(async () => {
		const body = (await request.json().catch(() => ({}))) as SaveBody;
		const { path, content, hash, message } = body;
		if (
			typeof path !== 'string' ||
			!path ||
			typeof content !== 'string' ||
			typeof hash !== 'string' ||
			!hash
		)
			throw new RepoError(400, 'path, content, and hash are required');
		const want = (await newerFlai(SAVE, 'design.get', () => repo().designSystem())).path;
		if (path !== want)
			throw new RepoError(
				400,
				`this endpoint saves only the design token file ${want}, not ${path}`
			);
		const { data, warnings } = await newerFlai(SAVE, 'file.save', () =>
			repo().saveFile({
				path,
				content,
				hash,
				message: typeof message === 'string' && message ? message : undefined
			})
		);
		return { ...data, log: warnings };
	});
