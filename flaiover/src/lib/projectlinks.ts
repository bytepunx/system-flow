// The project in every link and in the address bar (S-0878). A tab's project lives in memory, so
// a link that drops ?project= still works on a click, but the address bar then loses it, and a
// reload, a link opened in a new tab, or a copied link lands in whichever project another tab
// picked last. projectHref adds it to one href; tagLinks adds it to every link drawn under a root
// as it is drawn, so no page has to remember to; keepProjectInUrl puts it back in the address bar
// after a navigation (a goto(), a form) that left it out.

const PARAM = 'project';
const SCHEME = /^[a-z][a-z\d+.-]*:/i;

/** The origin hrefs are judged against: the page's, where there is one. */
function pageOrigin(): string | undefined {
	return typeof location === 'undefined' ? undefined : location.origin;
}

/**
 * href with `project=<project>` added to its query, keeping the query it has and its hash, and its
 * form: a path stays a path. Left as it is when there is no project, when it names a project of its
 * own, when it is empty or a hash on this page, and when it leaves this origin or is not http(s)
 * (mailto:, blob:): another site, and a document the browser makes, have no project.
 */
export function projectHref(
	href: string,
	project: string | null | undefined,
	origin: string | undefined = pageOrigin()
): string {
	if (!project || href === '' || href.startsWith('#')) return href;
	if (SCHEME.test(href) || href.startsWith('//')) {
		if (!origin) return href;
		let url: URL;
		try {
			url = new URL(href, origin);
		} catch {
			return href;
		}
		if ((url.protocol !== 'http:' && url.protocol !== 'https:') || url.origin !== origin)
			return href;
	}
	const at = href.indexOf('#');
	const main = at < 0 ? href : href.slice(0, at);
	const hash = at < 0 ? '' : href.slice(at);
	const q = main.indexOf('?');
	const path = q < 0 ? main : main.slice(0, q);
	const query = q < 0 ? '' : main.slice(q + 1);
	if (new URLSearchParams(query).has(PARAM)) return href;
	const added = `${PARAM}=${encodeURIComponent(project)}`;
	const sep = query === '' || query.endsWith('&') ? '' : '&';
	return `${path}?${query}${sep}${added}${hash}`;
}

/** What the tagger set an anchor's href to, and what it was before: an href still equal to `to` is
 * the tagger's own, retagged from `from` when the project changes; any other was set since, by
 * Svelte or a page, and is judged afresh. */
const tagged = new WeakMap<Element, { from: string; to: string }>();

/** Tag one anchor with the project, or retag it if the tagger tagged it for another. */
function tagOne(a: Element, project: string | null): void {
	const href = a.getAttribute('href');
	if (href === null) return;
	const mine = tagged.get(a);
	let from = href;
	if (mine && href === mine.to) from = mine.from;
	else if (mine) tagged.delete(a);
	const to = projectHref(from, project);
	if (to === href) return;
	if (to === from) tagged.delete(a);
	else tagged.set(a, { from, to });
	a.setAttribute('href', to);
}

/** The anchors with an href at or under node. */
function anchors(node: Node): Element[] {
	if (!(node instanceof Element)) return [];
	const found = [...node.querySelectorAll('a[href]')];
	return node.matches('a[href]') ? [node, ...found] : found;
}

/**
 * Tag every link under root with the project, as projectHref does, and retag those it tagged for
 * another project. Called again when the project changes: a link that names a project of its own,
 * as the switcher's and the overview's do, is never touched. A link with `download` is tagged too:
 * a same-origin download is an API path, which answers for the project it names.
 */
export function tagAll(root: ParentNode, project: string | null): void {
	for (const a of root.querySelectorAll('a[href]')) tagOne(a, project);
}

/**
 * Tag the links under root now and as they are drawn or their href is changed, for the project
 * project() gives at the time. Returns the function that stops it. The tagger's own setAttribute
 * comes back to it as a mutation, which finds the href already tagged and leaves it, so it does not
 * loop.
 */
export function tagLinks(root: ParentNode & Node, project: () => string | null): () => void {
	tagAll(root, project());
	const observer = new MutationObserver((records) => {
		const current = project();
		for (const r of records) {
			// an href on something other than a link, a <link> or an svg <use>, is not one to follow
			if (r.type === 'attributes') {
				if (r.target instanceof Element && r.target.matches('a[href]')) tagOne(r.target, current);
			} else for (const n of r.addedNodes) for (const a of anchors(n)) tagOne(a, current);
		}
	});
	observer.observe(root, {
		childList: true,
		subtree: true,
		attributes: true,
		attributeFilter: ['href']
	});
	return () => observer.disconnect();
}

/** The project the address bar names, or null when it names none. */
export function urlProject(): string | null {
	if (typeof location === 'undefined') return null;
	return new URLSearchParams(location.search).get(PARAM) || null;
}

/**
 * Put the project into the address bar when it is set and the address names none, replacing the
 * entry rather than adding one. replace does the writing: the layout gives SvelteKit's
 * replaceState, so the router's own record of the entry is kept.
 */
export function keepProjectInUrl(project: string | null, replace: (url: URL) => void): void {
	if (!project || typeof location === 'undefined') return;
	const url = new URL(location.href);
	if (url.searchParams.has(PARAM)) return;
	url.searchParams.set(PARAM, project);
	replace(url);
}
