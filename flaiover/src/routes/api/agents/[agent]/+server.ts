// The pages of the agents that work stories (S-0950): the story's agent's runs from agent.status
// and its log made of them, a sub-agent's role as the project's default agent names it and the
// stories whose usage records its runs (ADR-0370), and for each whether the settings host action
// is on, each asked of flai on the host and shaped by $lib/storyagents.

import { repo, RepoError } from '$lib/server/repo';
import { respond } from '$lib/server/respond';
import type { HostAgent } from '$lib/activity';
import { activityPageAsked } from '$lib/strategic';
import {
	STORY_AGENTS,
	storyAgentName,
	storyAgentView,
	subAgentView,
	type ProjectInfo,
	type StoryAgentName,
	type StoryAgentsView,
	type SubAgentUsage
} from '$lib/storyagents';
import type { RequestHandler } from './$types';

/** An answer of flai's, or null when flai cannot be asked: the page reads it as off and unset. */
const orNull = <T>(asked: Promise<T>): Promise<T | null> => asked.catch(() => null);

/** The path's agent, or 404 naming the agents there are, asking flai nothing. */
function named(name: string): StoryAgentName {
	const agent = storyAgentName(name);
	if (!agent)
		throw new RepoError(
			404,
			`no agent page named ${JSON.stringify(name)}: open one of ${STORY_AGENTS.map((a) => `/agents/${a}`).join(', ')}`
		);
	return agent;
}

/**
 * GET ?page&size: the agent the path names, story-agent, explorer, or verifier, with its name and
 * title, whether the settings host action is on (project.info's host_actions.settings) and the
 * command that turns it on, whether the agent host action is on (agent.status's enabled), under
 * which flai serve starts story agents and so their sub-agents, and the page asked for of its
 * activity, newest first, with which page it is (S-0947). For the story's agent: every story's
 * newest run from agent.status, newest first, its log made of those runs, and its settings, the
 * default agent and the restart limit in effect with its source, project.info's agent_restarts
 * (ADR-0368), null from an older flai that gives none. For a sub-agent: its role's harness and
 * model from the default agent, the Agents settings page that sets them, and the stories whose
 * usage records its runs, usage.subagents with the agent's name as its type, newest first, with
 * recorded false when that ask fails, as from an older flai that does not know it, and an empty
 * log. agent.status failing is the story's agent's error, since its runs are the page's subject;
 * project.info failing reads as the action off and nothing set. Any other name is 404.
 */
export const GET: RequestHandler = ({ params, url }) =>
	respond(async (): Promise<StoryAgentsView> => {
		const agent = named(params.agent);
		const asked = activityPageAsked(url.searchParams);
		const info = orNull(repo().ask<ProjectInfo>('project.info'));
		if (agent !== 'story-agent') {
			// agent.status says only whether the agent host action is on here, so it may fail
			const [known, status, usage] = await Promise.all([
				info,
				orNull(repo().ask<HostAgent>('agent.status')),
				orNull(repo().ask<SubAgentUsage>('usage.subagents', { type: agent }))
			]);
			return subAgentView(agent, known, asked, status, usage);
		}
		// with finished, since this page lists the runs of finished stories too (S-0611)
		const [status, known] = await Promise.all([
			repo().ask<HostAgent>('agent.status', { finished: true }),
			info
		]);
		return storyAgentView(status, known, asked);
	});
