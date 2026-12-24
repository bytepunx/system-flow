import { repo, RepoError, type DocLint } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import {
	joinPrompt,
	PROMPT_MARKER,
	splitPrompt,
	type Prompt
} from '$lib/components/PromptEditor.svelte';
import type { SettingsView } from '$lib/settings';
import type { RequestHandler } from './$types';

/** The assistant's role file (S-0953): flai's baseline above its marker, the project's text below. */
const ROLE_FILE = 'design/workflows/roles/assistant.md';
const MESSAGE = "Edit the assistant's project additions";

type Shown = { path: string; content: string; hash: string };

/**
 * The role file as flai's doc.show reads it now, split at its marker. One that is not there is a
 * 404 and one with no marker a 422, each naming the file.
 */
async function read() {
	let doc: Shown;
	try {
		doc = (await repo().run<Shown>('doc.show', { path: ROLE_FILE })).data;
	} catch (e) {
		if (e instanceof RepoError && (e.status === 404 || /does not exist/.test(e.message)))
			throw new RepoError(
				404,
				`${ROLE_FILE} does not exist in this project, so the assistant has no prompt to edit: ${e.message}`
			);
		throw e;
	}
	const parts = splitPrompt(doc.content);
	if (!parts)
		throw new RepoError(
			422,
			`${ROLE_FILE} has no ${PROMPT_MARKER} line, so the project's additions cannot be told from flai's baseline`
		);
	return { doc, parts };
}

/** Whether the settings host action is on for the project, and the command that turns it on. */
async function gate() {
	const view = await repo().ask<SettingsView>('settings.get');
	return { editable: view.here === true, enable: view.enable };
}

/**
 * GET: the assistant's prompt (S-0956), its role file through flai's doc.show: the path, the front
 * matter, flai's baseline (the body above the marker line), the project's additions (the text below
 * it), the hash it was read with, and from settings.get whether the settings host action is on, with
 * the command that turns it on.
 */
export const GET: RequestHandler = () =>
	respond(async (): Promise<Prompt> => {
		const [{ doc, parts }, g] = await Promise.all([read(), gate()]);
		return { path: doc.path, ...parts, hash: doc.hash, ...g };
	});

type SaveBody = { additions?: unknown; hash?: unknown };

/**
 * PUT { additions, hash }: save the project's additions alone. No host method gates doc.save on the
 * settings action, so this route does, from settings.get as the Settings tab's writes are gated: 403
 * while it is off, a refusal naming no command, with the settings action and, for an older page, its
 * enable command as data (S-1036). It reads the file again, rebuilds it with the front matter and
 * the baseline exactly as read, the marker, and the new text, and lints the whole with doc.lint,
 * refusing 422 { error, findings } on any finding (a host flai without doc.lint leaves it to the
 * save's own check). Then doc.save with the client's hash commits it, so a change made since the
 * client read it is a 409 { error, current, hash, diff }, and content flai refuses a 422 with its
 * findings. It answers the prompt as saved, with the new hash.
 */
export const PUT: RequestHandler = ({ request }) =>
	respond(async () => {
		const body = (await request.json().catch(() => ({}))) as SaveBody;
		if (typeof body.additions !== 'string' || typeof body.hash !== 'string' || !body.hash)
			throw new RepoError(400, 'additions and hash are required');
		const g = await gate();
		if (!g.editable)
			throw new RepoError(
				403,
				"The settings host action is off for this project, so the dashboard may not change the assistant's prompt.",
				{ action: 'settings', enable: g.enable }
			);
		const { doc, parts } = await read();
		const content = joinPrompt(parts, body.additions);
		let lint: DocLint | null = null;
		try {
			lint = await repo().docLint(doc.path, content);
		} catch (e) {
			if (!(e instanceof RepoError && e.status === 501)) throw e;
		}
		if (lint?.findings.length)
			throw new RepoError(
				422,
				`flai's markdown lint refuses the text: ${lint.findings.length} finding${lint.findings.length === 1 ? '' : 's'}`,
				{ findings: lint.findings }
			);
		const { data, warnings } = await repo().write<Record<string, unknown>>('doc.save', {
			path: doc.path,
			content,
			hash: body.hash,
			message: MESSAGE
		});
		// The parts as sent; flai may have bumped the front matter's updated: date, which the hash it
		// answers covers and which no part the editor shows or lints with depends on.
		const saved = splitPrompt(content)!;
		return {
			...data,
			path: doc.path,
			...saved,
			hash: typeof data?.hash === 'string' ? data.hash : doc.hash,
			...g,
			log: warnings
		};
	});
