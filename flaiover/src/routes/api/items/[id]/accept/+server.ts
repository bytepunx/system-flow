import { repo, RepoError } from '$lib/server/repo';
import type { RequestHandler } from './$types';

/** What a lost connection adds to its message: the acceptance may be done; the page offers Reload. */
const LOST =
	'. The acceptance may have completed on the host: reload to see whether it did before accepting again.';

/**
 * POST: accept the item as the designer (flai's accept.run on the host, S-0075) and stream what
 * happens as newline-delimited JSON (S-0041): { event: "progress", step, msg } for each step flai
 * logs, { event: "warning", msg } for its warnings, then { event: "done", result } or
 * { event: "error", error, status, data? } with flai's message verbatim, and what flai sent with it
 * as data: a refusal for lint the fix left, { id, reason, findings }, each finding a file to open
 * and correct (ADR-0140, S-0378), or a send back for a rebase that stopped,
 * { id, reason, sent_back, branch, base, conflicts, thread } (ADR-0248). The main checkout's
 * uncommitted files are flai's to commit or leave (ADR-0248): the body carries no choice about
 * them, and an include_uncommitted or keep_removals an older page sends is ignored. The steps
 * arrive as progress notifications over the channel while the acceptance runs. The HTTP status is
 * 200 once the stream starts; the last line says how it ended. A refusal's data carries the actions
 * that resolve it (S-1036, ADR-0402), flai's Accept of this item among them labelled Accept again,
 * as the page draws it. When the connection to flai is lost on the way the acceptance may still
 * have completed on the host: the error says so, naming no command, and carries reload: true, for
 * the page to offer a Reload.
 */
type Step = { level?: string; msg?: string; step?: string; detail?: string };

/**
 * data with each action that accepts the item, flai's accept.run for id, labelled Accept again: in a
 * refused acceptance it is the acceptance tried again (design inventory B1, B7). The rest as flai
 * sent it.
 */
function againOf(data: Record<string, unknown>, id: string): Record<string, unknown> {
	if (!Array.isArray(data.actions)) return data;
	const actions = data.actions.map((a: unknown) => {
		const x = a as { method?: unknown; params?: { id?: unknown } | null } | null;
		return x?.method === 'accept.run' && x.params?.id === id
			? { ...(a as object), label: 'Accept again' }
			: a;
	});
	return { ...data, actions };
}

export const POST: RequestHandler = async ({ params }) => {
	const encoder = new TextEncoder();
	const stream = new ReadableStream<Uint8Array>({
		async start(controller) {
			const send = (line: Record<string, unknown>) =>
				controller.enqueue(encoder.encode(JSON.stringify(line) + '\n'));
			try {
				const { data } = await repo().write<Record<string, unknown>>(
					'accept.run',
					{ id: params.id },
					{
						timeoutMs: 600000,
						onProgress: (value) => {
							const e = (value ?? {}) as Step;
							if (e.msg === 'acceptance step')
								send({ event: 'progress', step: e.step, msg: String(e.detail ?? e.step) });
							else if (e.level === 'WARN')
								send({ event: 'warning', msg: String(e.detail ?? e.msg) });
						}
					}
				);
				send({ event: 'done', result: data });
			} catch (e) {
				const status = e instanceof RepoError ? e.status : 500;
				const lost = status === 502 || status === 504;
				const data = e instanceof RepoError ? e.data : undefined;
				send({
					event: 'error',
					status,
					error: (e instanceof Error ? e.message : String(e)) + (lost ? LOST : ''),
					...(data ? { data: againOf(data, params.id) } : {}),
					...(lost ? { reload: true } : {})
				});
			}
			controller.close();
		}
	});
	return new Response(stream, {
		headers: { 'content-type': 'application/x-ndjson', 'cache-control': 'no-store' }
	});
};
