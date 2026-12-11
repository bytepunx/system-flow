import { error } from '@sveltejs/kit';
import { STORY_AGENTS, storyAgentName, type StoryAgentName } from '$lib/storyagents';
import type { PageLoad } from './$types';

/** The agent that works stories the path names (S-0950), or a 404 naming the pages there are. */
export const load: PageLoad = ({ params }): { agent: StoryAgentName } => {
	const agent = storyAgentName(params.agent);
	if (!agent)
		error(
			404,
			`No agent page "${params.agent}": open one of ${STORY_AGENTS.map((a) => `/agents/${a}`).join(', ')}`
		);
	return { agent };
};
