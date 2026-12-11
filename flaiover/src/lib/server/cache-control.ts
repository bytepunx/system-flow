// How a browser may keep the HTML shell (S-0942). Every page is the same shell, naming the build's
// entry files, so a shell kept past a deployment loads the old build, or files the new container
// no longer has.

/** The response, with an HTML page that says nothing of caching made `no-cache`: the browser asks
 * the server before it uses a copy it kept. Any other response is left as it is. */
export function revalidateHtml(response: Response): Response {
	const type = response.headers.get('content-type') ?? '';
	if (type.startsWith('text/html') && !response.headers.has('cache-control'))
		response.headers.set('cache-control', 'no-cache');
	return response;
}
