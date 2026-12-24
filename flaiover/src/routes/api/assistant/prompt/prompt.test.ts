import { afterAll, beforeAll, beforeEach, describe, expect, it } from 'vitest';
import { Repo, useRepo, type Ask } from '$lib/server/repo';
import { AgentError } from '$lib/server/agent';
import { joinPrompt, splitPrompt } from '$lib/components/PromptEditor.svelte';

// /api/assistant/prompt (S-0956): the assistant's role file split at its marker, and a save of the
// project's additions alone, over a scripted host channel.

type Handler = (event: never) => Promise<Response>;

const FRONT = '---\ntitle: Assistant\nupdated: 2026-12-12\nstatus: active\nname: assistant\n---\n';
const BASELINE = '\n# Assistant\n\nYou are the assistant.\n\n1. Answer from the project.\n\n';
const MARKER = '<!-- system-flow:end-of-baseline -->';
const ADDITIONS = '## Project additions\n\n- Answer in British English.\n';
const FILE = `${FRONT}${BASELINE}${MARKER}\n\n${ADDITIONS}`;
const HASH = 'a'.repeat(64);

let asked: { method: string; params: Record<string, unknown> }[] = [];
let script: Record<string, { data?: unknown; error?: unknown }> = {};
const channel = (async (method: string, params: Record<string, unknown> = {}) => {
	asked.push({ method, params });
	const s = script[method];
	if (!s) throw new Error(`unscripted method ${method}`);
	if (s.error) throw s.error;
	return method === 'settings.get' || method === 'project.info' || method === 'doc.lint'
		? s.data
		: { data: s.data, warnings: [] };
}) as Ask;

describe('splitPrompt and joinPrompt', () => {
	it('splits at the marker line: front matter, the baseline above it, the text below it', () => {
		expect(splitPrompt(FILE)).toEqual({
			frontMatter: FRONT,
			baseline: BASELINE,
			additions: ADDITIONS
		});
	});

	it('joins the parts back into the file byte for byte', () => {
		const parts = splitPrompt(FILE)!;
		expect(joinPrompt(parts, parts.additions)).toBe(FILE);
	});

	it('keeps one blank line under the marker and one trailing newline, and the marker alone for no text', () => {
		const parts = splitPrompt(FILE)!;
		expect(joinPrompt(parts, '\n\n## Project additions\n\nMore.\n\n\n')).toBe(
			`${FRONT}${BASELINE}${MARKER}\n\n## Project additions\n\nMore.\n`
		);
		expect(joinPrompt(parts, '  \n')).toBe(`${FRONT}${BASELINE}${MARKER}\n`);
		expect(splitPrompt(`${FRONT}${BASELINE}${MARKER}\n`)!.additions).toBe('');
	});

	it('has no parts for a file with no marker line, and no front matter for a file without one', () => {
		expect(splitPrompt(`${FRONT}${BASELINE}`)).toBeNull();
		expect(splitPrompt(`${FRONT}text ${MARKER} inline\n`)).toBeNull();
		expect(splitPrompt(`# A\n\n${MARKER}\n\nB\n`)).toEqual({
			frontMatter: '',
			baseline: '# A\n\n',
			additions: 'B\n'
		});
	});
});

describe('/api/assistant/prompt (S-0956)', () => {
	let GET: Handler;
	let put: (body: unknown) => Promise<Response>;
	const saves = () => asked.filter((a) => a.method === 'doc.save');

	beforeAll(async () => {
		useRepo(new Repo('/nowhere', channel));
		const mod = await import('./+server');
		GET = mod.GET as unknown as Handler;
		const PUT = mod.PUT as unknown as Handler;
		put = (body) =>
			PUT({
				request: new Request('http://x/api/assistant/prompt', {
					method: 'PUT',
					body: JSON.stringify(body)
				})
			} as never);
	});
	beforeEach(() => {
		asked = [];
		script = {
			'project.info': { data: { name: 'Flow', key: 'flow' } },
			'settings.get': {
				data: { here: true, everywhere: false, enable: 'flai serve enable settings' }
			},
			'doc.show': {
				data: {
					path: 'design/workflows/roles/assistant.md',
					content: FILE,
					hash: HASH,
					mode: 'full'
				}
			},
			'doc.lint': { data: { path: 'design/workflows/roles/assistant.md', findings: [] } },
			'doc.save': {
				data: {
					path: 'design/workflows/roles/assistant.md',
					hash: 'b'.repeat(64),
					committed: true,
					commit: 'abc1234',
					warnings: []
				}
			}
		};
	});
	afterAll(() => useRepo(null));

	it('answers the baseline, the additions, the hash, and whether settings is on', async () => {
		const r = await GET({} as never);
		expect(r.status).toBe(200);
		expect(await r.json()).toMatchObject({
			path: 'design/workflows/roles/assistant.md',
			frontMatter: FRONT,
			baseline: BASELINE,
			additions: ADDITIONS,
			hash: HASH,
			editable: true,
			enable: 'flai serve enable settings'
		});
		expect(asked.find((a) => a.method === 'doc.show')!.params).toMatchObject({
			path: 'design/workflows/roles/assistant.md'
		});
	});

	it('says the settings host action is off, with its command', async () => {
		script['settings.get'] = {
			data: { here: false, everywhere: false, enable: 'flai serve enable settings' }
		};
		expect(await (await GET({} as never)).json()).toMatchObject({
			editable: false,
			enable: 'flai serve enable settings'
		});
	});

	it('refuses a role file that is missing (404) or has no marker (422), naming it', async () => {
		script['doc.show'] = {
			error: new AgentError(500, 'design/workflows/roles/assistant.md does not exist', -32603)
		};
		const missing = await GET({} as never);
		expect(missing.status).toBe(404);
		expect((await missing.json()).error).toContain('design/workflows/roles/assistant.md');

		script['doc.show'] = {
			data: {
				path: 'design/workflows/roles/assistant.md',
				content: `${FRONT}${BASELINE}`,
				hash: HASH
			}
		};
		const unmarked = await GET({} as never);
		expect(unmarked.status).toBe(422);
		const error = (await unmarked.json()).error;
		expect(error).toContain('design/workflows/roles/assistant.md');
		expect(error).toContain(MARKER);
	});

	it("saves only the project's text: front matter and baseline as read, byte for byte", async () => {
		const r = await put({ additions: '## Project additions\n\n- Be brief.\n', hash: HASH });
		expect(r.status).toBe(200);
		const want = `${FRONT}${BASELINE}${MARKER}\n\n## Project additions\n\n- Be brief.\n`;
		expect(asked.find((a) => a.method === 'doc.lint')!.params).toEqual({
			path: 'design/workflows/roles/assistant.md',
			content: want
		});
		expect(saves()).toHaveLength(1);
		const sent = saves()[0].params;
		expect(sent).toMatchObject({
			path: 'design/workflows/roles/assistant.md',
			hash: HASH,
			message: "Edit the assistant's project additions"
		});
		expect(sent.content).toBe(want);
		expect((sent.content as string).startsWith(`${FRONT}${BASELINE}${MARKER}\n`)).toBe(true);
		expect(await r.json()).toMatchObject({
			hash: 'b'.repeat(64),
			additions: '## Project additions\n\n- Be brief.\n',
			baseline: BASELINE,
			committed: true,
			commit: 'abc1234'
		});
	});

	it('refuses with 403 while settings is off, naming the action and no command, before reading or saving (S-1036)', async () => {
		script['settings.get'] = {
			data: { here: false, everywhere: false, enable: 'flai serve enable settings' }
		};
		const r = await put({ additions: 'x\n', hash: HASH });
		expect(r.status).toBe(403);
		const body = await r.json();
		expect(body.error).toBe(
			"The settings host action is off for this project, so the dashboard may not change the assistant's prompt."
		);
		expect(body.error).not.toContain('flai serve enable');
		expect(body.action).toBe('settings');
		expect(body.enable).toBe('flai serve enable settings');
		expect(asked.map((a) => a.method)).not.toContain('doc.show');
		expect(saves()).toHaveLength(0);
	});

	it('refuses a stale hash with 409, as flai answers it', async () => {
		script['doc.save'] = {
			error: new AgentError(
				500,
				'design/workflows/roles/assistant.md changed after it was loaded',
				-32009,
				{ current: FILE, hash: 'c'.repeat(64), diff: '-a\n+b' }
			)
		};
		const r = await put({ additions: 'x\n', hash: HASH });
		expect(r.status).toBe(409);
		expect(await r.json()).toMatchObject({
			error: expect.stringContaining('changed after it was loaded'),
			hash: 'c'.repeat(64)
		});
	});

	it('refuses with 422 and the findings when the lint has any, and saves nothing', async () => {
		const findings = [
			{
				line: 13,
				rule: 'MD012',
				alias: 'no-multiple-blanks',
				message: 'Multiple consecutive blank lines'
			}
		];
		script['doc.lint'] = { data: { path: 'design/workflows/roles/assistant.md', findings } };
		const r = await put({ additions: '## Project additions\n\n\n\nx\n', hash: HASH });
		expect(r.status).toBe(422);
		const body = await r.json();
		expect(body.findings).toEqual(findings);
		expect(body.error).toContain('lint');
		expect(saves()).toHaveLength(0);
	});

	it('requires additions and hash', async () => {
		expect((await put({ additions: 'x' })).status).toBe(400);
		expect((await put({ hash: HASH })).status).toBe(400);
	});
});
