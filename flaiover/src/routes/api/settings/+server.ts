import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import { authDisabled, isSecure, sessionCookie, setToken } from '$lib/server/auth';
import {
	SETTINGS_KINDS,
	SETTINGS_READS,
	type HarnessProbe,
	type SettingsKind,
	type SettingsRead,
	type SettingsView,
	type SharedCheck
} from '$lib/settings';
import type { RequestHandler } from './$types';

/**
 * GET: the host's settings as they apply to this project (S-0105), flai's settings.get: every host
 * action and where it is on, the default agent, the agent's command and harnesses, this project's
 * own checks beside its manifest's and which apply (ADR-0341), the import folders, the MCP server,
 * and whether the dashboard may change them, here and for every project. No token is ever in it.
 */
export const GET: RequestHandler = () => respond(() => repo().ask<SettingsView>('settings.get'));

/**
 * POST {kind, ...params}: one change, flai's settings.<kind>, gated on the host by the settings
 * action (403 with the command that enables it). A refusal keeps what flai said beside its message:
 * settings.manifest's (S-0229) is a 422, or a 400 for a key or shape the host API refuses, each with
 * `refused`, every field and why, so that the panel can say it under the field. A rotated
 * dashboard token is taken here at once:
 * the server checks the new one from now on, and the session that asked gets a cookie with it, so
 * it stays logged in while every other session and agent must log in again. The answer carries
 * the new login link, never the token alone. dashboard_hosts (S-0489) sets the hosts the dashboard
 * accepts; it is passed through as the others are, and this container keeps the list it was
 * started with until it is restarted. subproject (S-0491) adds, changes, or removes an entry of the
 * manifest's projects: kind names the setting, so the sub-project's own kind comes as
 * subproject_kind and goes to flai as kind, and flai's answer's project, the entry as written,
 * comes back as subproject, since every answer's project is this project's name and key (ADR-0024).
 * check and checks_timeout change this project's own checks alone (ADR-0341 §1, §2): the request
 * names its project as every one does, and flai writes that project's entry.
 * harness adds, clones, turns on or off, removes, resets, or changes a harness of the project's list
 * (ADR-0367); harness_test (S-0946) is a read like shared_check, with no host action: it answers the
 * probe, {harness, type, passed, checks}, a failed check included, as flai gives it.
 */
export const POST: RequestHandler = async ({ request, url }) => {
	const body = (await request.json().catch(() => ({}))) as Record<string, unknown>;
	const kind = body.kind as SettingsKind | SettingsRead;
	let cookie: string | null = null;
	const res = await respond(async () => {
		const params = { ...body };
		delete params.kind;
		if (kind === 'subproject' && 'subproject_kind' in params) {
			params.kind = params.subproject_kind;
			delete params.subproject_kind;
		}
		if (kind === 'harness_test') {
			const { data, warnings } = await repo().run<HarnessProbe>('settings.harness_test', params, {
				timeoutMs: 60000
			});
			return { ...data, warnings };
		}
		if (SETTINGS_READS.includes(kind as SettingsRead)) {
			const { data, warnings } = await repo().run<SharedCheck[]>(`settings.${kind}`, params);
			return { entries: data ?? [], warnings };
		}
		if (!SETTINGS_KINDS.includes(kind as SettingsKind)) {
			throw new RepoError(
				400,
				`kind must be one of ${[...SETTINGS_KINDS, ...SETTINGS_READS].join(', ')}`
			);
		}
		const timeoutMs = kind === 'mcp_token' || kind === 'dashboard_token' ? 60000 : 30000;
		const { data, warnings } = await repo().write<Record<string, unknown>>(
			`settings.${kind}`,
			params,
			{ timeoutMs }
		);
		if (kind === 'dashboard_token') {
			const token = typeof data?.token === 'string' ? data.token : '';
			if (token && !authDisabled()) {
				setToken(token);
				cookie = sessionCookie(token, isSecure(url, request.headers));
			}
			return { login_url: data?.login_url, warnings };
		}
		const answer: Record<string, unknown> = { ...(data ?? {}), warnings };
		if (kind === 'subproject') {
			answer.subproject = answer.project;
			delete answer.project;
		}
		return answer;
	});
	if (cookie) res.headers.append('set-cookie', cookie);
	return res;
};
