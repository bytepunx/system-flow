import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { Issue } from '$lib/issues';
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
