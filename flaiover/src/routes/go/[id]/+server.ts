import { error, redirect } from '@sveltejs/kit';
import { resolve } from '$app/paths';
import { idHref, idKind, type IdKind } from '$lib/idlinks';
import { issueDocPath, type Issue } from '$lib/issues';
import { projectHref } from '$lib/projectlinks';
import { AgentError } from '$lib/server/agent';
import { repo, RepoError, type DocNode, type Repo } from '$lib/server/repo';
import { adrs } from '$lib/server/search';
import type { RequestHandler } from './$types';

// Where an artifact ID leads (S-1048): an ADR, an issue, or a digest entry to its document, found
// through flai on the host; an epic, story, task, thread, or conversation to its own page. The
// request's ?project= goes on to the redirect, so a link opened in a new tab stays in its project.

/** The repo-relative path of the document an ADR, an issue, or a digest entry is, or undefined. */
async function docPath(r: Repo, kind: IdKind, id: string): Promise<string | undefined> {
	switch (kind) {
		case 'adr':
			return (await adrs(r)).find((a) => a.id === id)?.path;
		case 'issue': {
			const issues = (await r.run<Issue[]>('issue.list', {})).data;
			const issue = issues.find((i) => i.id === id);
			return issue && issueDocPath(issue.path);
		}
		case 'digest': {
			const folder = `${(await r.manifest()).layout.design}/digest`;
			// D-0001- never begins D-00012-…: the hyphen after the ID makes the match exact.
			const file = findDir(await r.docsTree(), folder)?.children?.find(
				(n) => n.kind === 'file' && n.name.startsWith(`${id}-`)
			);
			return file?.path;
		}
		default:
			return undefined;
	}
}

/** The folder at path in the documentation trees, or undefined. */
function findDir(nodes: DocNode[], path: string): DocNode | undefined {
	for (const n of nodes) {
		if (n.kind !== 'dir') continue;
		if (n.path === path) return n;
		if (path.startsWith(`${n.path}/`)) return findDir(n.children ?? [], path);
	}
	return undefined;
}

/** What a 404 says for an ID nothing matches. */
function notFound(kind: IdKind, id: string): string {
	if (kind === 'issue')
		return `No issue ${id} on main: an issue an open story recorded on its branch is listed once the story is accepted`;
	return `No ${kind === 'adr' ? 'ADR' : 'digest entry'} ${id} in this project`;
}

/**
 * GET: a redirect (307) to the page an artifact ID leads to, keeping ?project=; 404 naming the ID
 * when it is not an artifact ID or nothing matches it; a failed host read answers its own status.
 */
export const GET: RequestHandler = async ({ params, url }) => {
	const { id } = params;
	const kind = idKind(id);
	const href = idHref(id);
	if (!kind || !href)
		error(404, `No artifact "${id}": an ID is a prefix and digits, such as S-0001`);
	const project = url.searchParams.get('project');
	if (kind !== 'adr' && kind !== 'issue' && kind !== 'digest')
		redirect(307, projectHref(href, project));
	let path: string | undefined;
	try {
		path = await docPath(repo(), kind, id);
	} catch (e) {
		// a read that failed says nothing about whether the ID exists: answer its own status
		if (e instanceof RepoError || e instanceof AgentError) error(e.status, e.message);
		throw e;
	}
	if (!path) error(404, notFound(kind, id));
	redirect(307, projectHref(resolve('/docs/[...path]', { path }), project));
};
