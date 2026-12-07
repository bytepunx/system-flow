import { redirect } from '@sveltejs/kit';
import { resolve } from '$app/paths';
import { projectHref } from '$lib/projectlinks';
import type { PageLoad } from './$types';

// /charts goes on to the cycle-time chart in the project the request names (S-0878).
export const load: PageLoad = ({ url }) => {
	redirect(
		307,
		projectHref(resolve('/charts/[kind]', { kind: 'cycle-time' }), url.searchParams.get('project'))
	);
};
