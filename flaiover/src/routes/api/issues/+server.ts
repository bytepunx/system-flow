import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { Issue, IssueWritten } from '$lib/issues';
import type { RequestHandler } from './$types';

/**
 * GET ?story=S-nnnn | ?open_stories=1: the project's issues, closed ones too, each with the stories
 * its occurrences name and the open story that links it (flai's issue.list, S-0198). With story,
 * only the issues that story recorded, read from its worktree while it has one. With open_stories,
 * main's issues and then the open ones each story in progress or in review recorded on its branch,
 * each with `recorded_by` (S-0900); it lists every story's, so it is refused with story, as
 * issue.list refuses it.
 */
export const GET: RequestHandler = ({ url }) =>
	respond(async () => {
		const story = url.searchParams.get('story');
		const openStories = url.searchParams.get('open_stories') === '1';
		if (story && openStories)
			throw new RepoError(400, 'open_stories lists every open story’s issues: give it or story');
		const params = story ? { story } : openStories ? { open_stories: true } : {};
		return (await repo().run<Issue[]>('issue.list', params)).data;
	});

/**
 * POST { title, class, story?, cost?, note? }: file an issue (flai's issue.new on the host, S-0982),
 * in the main checkout and committed there on its own. Answers the issue with committed, commit, and
 * commit_error, and flai's warnings as log; flai's refusals pass through with its words.
 */
export const POST: RequestHandler = ({ request }) =>
	respond(async () => {
		const body = (await request.json().catch(() => ({}))) as {
			title?: string;
			class?: string;
			story?: string;
			cost?: string;
			note?: string;
		};
		const { data, warnings } = await repo().write<Omit<IssueWritten, 'log'>>('issue.new', {
			title: body.title ?? '',
			class: body.class ?? '',
			...(body.story ? { story: body.story } : {}),
			...(body.cost ? { cost: body.cost } : {}),
			...(body.note ? { note: body.note } : {})
		});
		return { ...data, log: warnings } satisfies IssueWritten;
	});
