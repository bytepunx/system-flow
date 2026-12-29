// S-1077: a documentation page draws its mermaid diagrams in Chromium. The page's own requests are
// answered in the browser: /api/docs/file gives one document with a flowchart, a sequence, a state,
// a gantt, and an ER diagram, each with a word of its own. Each fenced block must become a
// pre.mermaid holding an svg of its own diagram type that shows its word, not the block's text left
// as it was and not mermaid's own error diagram ("Syntax error in text", aria-roledescription
// error), which mermaid draws in place of a diagram it cannot parse or lay out. A source mermaid
// cannot parse makes mermaid.run reject as well, and the page then shows that error in place of the
// whole document, which fails here too.
import { expect, test, type Route } from '@playwright/test';
import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { fakeBoard } from '../src/lib/board.fixture';

// what playwright.config.ts made for the run and gave the server
const dir = process.env.FLAIOVER_E2E_DIR ?? '';
const token = () => readFileSync(join(dir, 'token'), 'utf8').trim();

const PATH = 'design/system/diagrams.md';

/** Each diagram: its source, the aria-roledescription mermaid gives its svg, and its own word. */
const DIAGRAMS = [
	{
		kind: 'flowchart',
		role: 'flowchart-v2',
		word: 'Pelican',
		source: 'flowchart LR\n  A[Pelican] --> B{Sorted?}\n  B -->|yes| C[Shipped]'
	},
	{
		kind: 'sequence',
		role: 'sequence',
		word: 'Walrus',
		source: 'sequenceDiagram\n  Walrus->>Narwhal: hello\n  Narwhal-->>Walrus: welcome'
	},
	{
		kind: 'state',
		role: 'stateDiagram',
		word: 'Hibernating',
		source: 'stateDiagram-v2\n  [*] --> Hibernating\n  Hibernating --> Awake\n  Awake --> [*]'
	},
	{
		kind: 'gantt',
		role: 'gantt',
		word: 'Lantern',
		source:
			'gantt\n  title Harvest plan\n  dateFormat YYYY-MM-DD\n  section Autumn\n  Lantern festival :a1, 2026-10-01, 3d\n  Cider pressing :after a1, 2d'
	},
	{
		kind: 'ER',
		role: 'er',
		word: 'ORCHARD',
		source: 'erDiagram\n  ORCHARD ||--o{ TREE : grows\n  TREE ||--o{ APPLE : bears'
	}
];

const body =
	'# Diagrams\n\n' +
	DIAGRAMS.map((d) => `## A ${d.kind} diagram\n\n\`\`\`mermaid\n${d.source}\n\`\`\`\n`).join('\n');

/** The page's own requests, answered in the browser; any other goes on to the server. */
async function answer(route: Route) {
	const at = new URL(route.request().url()).pathname;
	const json = (b: unknown) => route.fulfill({ status: 200, json: b });
	if (at === '/api/docs/file') return json({ path: PATH, frontMatter: null, body });
	if (at === '/api/docs/tree')
		return json([{ name: 'diagrams.md', path: PATH, kind: 'file', title: 'Diagrams' }]);
	if (at === '/api/board') return json(fakeBoard([], { writable: false }));
	if (at === '/api/items' || at === '/api/threads') return json([]);
	return route.fallback();
}

test.use({ viewport: { width: 1280, height: 900 } });

test.beforeEach(async ({ context, baseURL }) => {
	await context.addCookies([{ name: 'flaiover_session', value: token(), url: baseURL! }]);
	await context.route(/\/api\//, answer);
});

test('a documentation page draws each of its mermaid diagrams, none left as text or an error', async ({
	page
}) => {
	await page.goto(`/docs/${PATH}`);
	const diagrams = page.locator('article pre.mermaid');
	await expect(diagrams).toHaveCount(DIAGRAMS.length);

	for (const [i, d] of DIAGRAMS.entries()) {
		const pre = diagrams.nth(i);
		const svg = pre.locator('svg');
		// drawn: one svg, not the block's text left as it was
		await expect(svg, `the ${d.kind} diagram is drawn as an svg`).toHaveCount(1);
		// its own diagram, with a label from its own source; this waits for mermaid to finish it,
		// since the svg it lays out in has no aria-roledescription yet
		await expect(svg, `the ${d.kind} diagram is a ${d.role}`).toHaveAttribute(
			'aria-roledescription',
			d.role
		);
		await expect(svg, `the ${d.kind} diagram shows ${d.word}`).toContainText(d.word);
		// not mermaid's error diagram in its place, checked once the diagram is finished
		await expect(svg, `the ${d.kind} diagram is not mermaid's error`).not.toHaveAttribute(
			'aria-roledescription',
			'error'
		);
		await expect(pre, `the ${d.kind} diagram is not mermaid's error`).not.toContainText(
			'Syntax error in text'
		);
	}
});
