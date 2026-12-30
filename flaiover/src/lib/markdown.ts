// Client-side markdown rendering for the documentation explorer. Runs in
// the browser from raw markdown served by /api/docs/file. Mermaid and shiki
// are loaded lazily by enhance() after the HTML is in the DOM, each
// repository markdown file the HTML links or names gets an edit control (S-0378),
// and each artifact ID it names links to where it leads (S-1051).
import MarkdownIt from 'markdown-it';
import anchor from 'markdown-it-anchor';
import taskLists from 'markdown-it-task-lists';
import type { StateCore, Token } from 'markdown-it';
import type { Attachment } from 'svelte/attachments';
import { editLink, fileRef, type EditLink, type LinkOptions } from './filelinks';
import { idHref, splitIds } from './idlinks';
import { logHref, splitLogPaths } from './logs';
import { projectState } from './project.svelte';

/** The id a heading gets, markdown-it-anchor's own rule: what a link to a document's heading ends with. */
export const slug = (heading: string): string =>
	encodeURIComponent(heading.trim().toLowerCase().replace(/\s+/g, '-'));

// Raw HTML in markdown renders as text, never as markup: documents, threads, and messages are
// written by agents, imported repositories, and forge reviews, and are data (I-0294). The
// plugins' checkboxes and permalinks are their own tokens and render whatever `html` says.
const md = new MarkdownIt({ html: false, linkify: true, typographer: false });
md.use(anchor, {
	slugify: slug,
	permalink: anchor.permalink.headerLink({ safariReaderFix: true })
});
md.use(taskLists, { enabled: false, label: true });

// Fenced mermaid blocks become <pre class="mermaid"> for the client renderer;
// other fences keep their language on the <code> element for shiki.
const defaultFence = md.renderer.rules.fence!;
md.renderer.rules.fence = (tokens, idx, options, env, self) => {
	const token = tokens[idx];
	const lang = token.info.trim().split(/\s+/)[0];
	if (lang === 'mermaid') {
		return `<pre class="mermaid">${md.utils.escapeHtml(token.content)}</pre>\n`;
	}
	return defaultFence(tokens, idx, options, env, self);
};

// A log path in text or in an inline code span links to the log page, with the project this tab
// views, as LogLink does (S-0785): flai serve names a failure's log on threads and messages, often
// in backticks, and the operator reads it there rather than in a shell. A code span keeps its code
// element inside the link. Fenced and indented code, and text already inside a link, stay as they are.
function linkTo(state: StateCore, attrs: [string, string][], inner: Token): Token[] {
	const open = new state.Token('link_open', 'a', 1);
	open.attrs = attrs;
	return [open, inner, new state.Token('link_close', 'a', -1)];
}

function logLink(state: StateCore, path: string, inner: Token): Token[] {
	return linkTo(
		state,
		[
			['href', logHref(path, projectState.current)],
			['title', `Show ${path}`],
			['data-path', path]
		],
		inner
	);
}

function leaf(state: StateCore, like: Token, content: string): Token {
	const t = new state.Token(like.type, like.tag, 0);
	t.content = content;
	t.markup = like.markup;
	return t;
}

// Replace each text and code span token of every inline block that is not inside a link. Fenced
// and indented code are blocks of their own, never inline, so no rule here reaches them.
function outsideLinks(state: StateCore, replace: (t: Token) => Token[]): void {
	for (const block of state.tokens) {
		if (block.type !== 'inline' || !block.children) continue;
		let inLink = 0;
		block.children = block.children.flatMap((t) => {
			if (t.type === 'link_open') inLink++;
			if (t.type === 'link_close') inLink--;
			if (inLink > 0 || (t.type !== 'text' && t.type !== 'code_inline')) return [t];
			return replace(t);
		});
	}
}

function linkLogPaths(state: StateCore): void {
	outsideLinks(state, (t) => {
		const parts = splitLogPaths(t.content);
		if (!parts.some((p) => 'path' in p)) return [t];
		return parts.flatMap((p) =>
			'path' in p ? logLink(state, p.path, leaf(state, t, p.path)) : [leaf(state, t, p.text)]
		);
	});
}
md.core.ruler.push('log_links', linkLogPaths);

// Each bare artifact ID in text links to where it leads in the dashboard, as lib/idlinks says
// (S-1051): documents, threads, and messages name stories, threads, and ADRs, and the operator
// follows them rather than searching. It runs after log_links, so an ID in a log path stays part of
// that link, and it leaves text inside any link as it is, which keeps an ID in a heading text, the
// anchor plugin having wrapped the heading in its permalink first, and the heading's id what it
// was. A code span is linked only when it is one ID whole, keeping its code element inside the
// link; an ID inside a path or a file's name stays text, as splitIds leaves it.
function linkIds(state: StateCore): void {
	outsideLinks(state, (t) => {
		if (t.type === 'code_inline') {
			const href = idHref(t.content);
			return href ? linkTo(state, [['href', href]], t) : [t];
		}
		const runs = splitIds(t.content);
		if (!runs.some((r) => r.link)) return [t];
		return runs.flatMap((r) =>
			r.link
				? linkTo(state, [['href', r.link.href]], leaf(state, t, r.text))
				: [leaf(state, t, r.text)]
		);
	});
}
md.core.ruler.push('id_links', linkIds);

/** Resolve a relative link against the directory of the current document. */
export function resolveRelative(docPath: string, href: string): string {
	const base = docPath.split('/').slice(0, -1);
	const parts = href.split('/');
	for (const p of parts) {
		if (p === '..') base.pop();
		else if (p !== '.' && p !== '') base.push(p);
	}
	return base.join('/');
}

/**
 * Rewrite links: relative .md links open in the explorer, other relative
 * links stay repository-relative under /docs, absolute URLs are untouched.
 */
export function rewriteLink(docPath: string, href: string): string {
	if (/^[a-z]+:/i.test(href) || href.startsWith('#') || href.startsWith('/')) return href;
	const [target, hash] = href.split('#');
	const resolved = resolveRelative(docPath, target);
	const withHash = hash ? `#${hash}` : '';
	return `/docs/${resolved}${withHash}`;
}

// Links are rewritten for the document being rendered, which render() passes in env.
const defaultLink =
	md.renderer.rules.link_open ??
	((tokens, idx, options, _env, self) => self.renderToken(tokens, idx, options));
md.renderer.rules.link_open = (tokens, idx, options, env, self) => {
	const href = tokens[idx].attrGet('href');
	if (href)
		tokens[idx].attrSet('href', rewriteLink((env as { docPath: string }).docPath, String(href)));
	return defaultLink(tokens, idx, options, env, self);
};

/** Render markdown to HTML with links rewritten for docPath and raw HTML shown as text. */
export function render(markdown: string, docPath: string): string {
	return md.render(markdown, { docPath });
}

/** The repository path of a rendered link to a markdown file, which render() pointed at the explorer. */
function linkedPath(a: HTMLAnchorElement): string | null {
	const m = /^\/docs\/([^#?]+\.md)(?:#.*)?$/.exec(a.getAttribute('href') ?? '');
	return m ? decodeURIComponent(m[1]) : null;
}

// A pencil, drawn rather than written, so that a control adds nothing to the text around it.
const PENCIL =
	'<svg viewBox="0 0 16 16" width="12" height="12" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><path d="M11 2.5 13.5 5 5 13.5H2.5V11z"/></svg>';

/** Put a control that opens the editor right after an element, once. */
function placeControl(el: Element, edit: EditLink): void {
	const next = el.nextSibling;
	if (next?.nodeType === 1 && (next as Element).hasAttribute('data-edit')) return;
	const button = el.ownerDocument.createElement('button');
	button.type = 'button';
	button.className = 'ml-1 rounded px-1 text-xs text-muted hover:text-ink';
	button.dataset.edit = edit.path;
	if (edit.line) button.dataset.editLine = String(edit.line);
	button.setAttribute('aria-label', edit.label);
	button.title = edit.label;
	button.innerHTML = PENCIL;
	button.addEventListener('click', edit.open);
	el.after(button);
}

/**
 * Give each link to a repository markdown file, and each inline code span that names one with an
 * optional `:line`, an edit control beside it that opens the editor at that line; following the
 * link still shows the rendered document. Files the editor cannot edit get none.
 */
export function addEditControls(root: HTMLElement, opts: LinkOptions = {}): void {
	for (const a of root.querySelectorAll<HTMLAnchorElement>('a[href]')) {
		const path = linkedPath(a);
		const edit = path && editLink({ path }, opts);
		if (edit) placeControl(a, edit);
	}
	for (const code of root.querySelectorAll<HTMLElement>('code')) {
		if (code.closest('pre, a')) continue;
		const ref = fileRef(code.textContent ?? '', opts.layout);
		const edit = ref && editLink(ref, opts);
		if (edit) placeControl(code, edit);
	}
}

/** An attachment that renders markdown into its element, with edit controls, for markdown shown without enhance(). */
export function markdownInto(
	markdown: string,
	docPath: string,
	opts: LinkOptions = {}
): Attachment<HTMLElement> {
	return (node) => {
		node.innerHTML = render(markdown, docPath);
		addEditControls(node, opts);
	};
}

/**
 * After the HTML is in the DOM: add edit controls, unless `edit` is false, then render mermaid
 * diagrams and highlight code.
 */
export async function enhance(
	root: HTMLElement,
	dark: boolean,
	edit: LinkOptions | false = {}
): Promise<void> {
	if (edit) addEditControls(root, edit);
	const diagrams = root.querySelectorAll<HTMLElement>('pre.mermaid');
	if (diagrams.length) {
		const mermaid = (await import('mermaid')).default;
		mermaid.initialize({
			startOnLoad: false,
			theme: dark ? 'dark' : 'default',
			securityLevel: 'strict'
		});
		await mermaid.run({ nodes: diagrams });
	}
	const blocks = [...root.querySelectorAll<HTMLElement>('pre > code[class*="language-"]')];
	if (blocks.length) {
		const { codeToHtml } = await import('shiki');
		for (const code of blocks) {
			const lang = code.className.replace(/.*language-(\S+).*/, '$1');
			try {
				const html = await codeToHtml(code.textContent ?? '', {
					lang,
					theme: dark ? 'github-dark' : 'github-light'
				});
				code.parentElement!.outerHTML = html;
			} catch {
				// unknown language: leave the plain block
			}
		}
	}
}
