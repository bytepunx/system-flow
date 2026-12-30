import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest';
import http from 'node:http';
import { generateKeyPairSync, sign } from 'node:crypto';
import { mkdtempSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import type { AddressInfo } from 'node:net';
import WebSocket from 'ws';
import { GET } from './+server';
import {
	AgentHub,
	AgentRegistry,
	CLOSE_UNSIGNED,
	connectedWithin,
	PROTOCOL,
	proof,
	registry,
	resetAgent,
	REQUIRED_METHODS
} from '$lib/server/agent';

const KEY = 'agent-credential-for-tests';

beforeAll(() => {
	const dir = mkdtempSync(join(tmpdir(), 'flaiover-projects-'));
	const file = join(dir, 'agent-key');
	writeFileSync(file, KEY);
	process.env.FLAIOVER_AGENT_KEY_FILE = file;
});

/** How long connect waits for the registry to take a flai up: below vitest's 5 s limit, so that a
 * run reports connect's error and not a timeout. */
const TAKEN_UP_MS = 4000;

// A minimal flai, over a real socket: enough to answer the three methods the glance route asks for
// (S-0080). Duplicated from agent.test.ts rather than shared, since it is the only thing this file
// needs from there.
function connect(
	url: string,
	answer: (method: string) => unknown | Promise<unknown>,
	project: { key: string; name: string },
	hello: Record<string, unknown> = { protocol: 1 },
	ms = TAKEN_UP_MS
): Promise<WebSocket> {
	return new Promise((resolve, reject) => {
		const ws = new WebSocket(url);
		const mine = 'c'.repeat(32);
		let proven = false;
		ws.on('open', () =>
			ws.send(
				JSON.stringify({
					jsonrpc: '2.0',
					id: 'hello',
					method: 'hello',
					params: { nonce: mine, flai: '9.9.9', project, methods: REQUIRED_METHODS, ...hello }
				})
			)
		);
		ws.on('message', (data) => {
			const m = JSON.parse(data.toString());
			if (!proven) {
				proven = true;
				ws.send(
					JSON.stringify({
						jsonrpc: '2.0',
						method: 'hello.prove',
						params: { proof: proof(KEY, 'flai', m.result.nonce, mine) }
					})
				);
				return;
			}
			void Promise.resolve(answer(m.method)).then((result) => {
				if (result !== undefined) ws.send(JSON.stringify({ jsonrpc: '2.0', id: m.id, result }));
				// undefined means: never answer, to test a stall.
			});
		});
		ws.on('error', reject);
		void connectedWithin(registry().hub(project.key), ms).then((up) => {
			if (up) return resolve(ws);
			ws.terminate();
			reject(new Error(`the registry did not take up project "${project.key}" in ${ms} ms`));
		});
	});
}

// A flai the dashboard refuses as unsigned: it says hello and is closed before any proof (S-0237).
function refused(
	url: string,
	project: { key: string; name: string },
	hello: Record<string, unknown>
): Promise<number> {
	return new Promise((resolve, reject) => {
		const ws = new WebSocket(url);
		ws.on('open', () =>
			ws.send(
				JSON.stringify({
					jsonrpc: '2.0',
					id: 'hello',
					method: 'hello',
					params: { nonce: 'c'.repeat(32), flai: '9.9.8', project, ...hello }
				})
			)
		);
		ws.on('close', (code) => resolve(code));
		ws.on('error', reject);
	});
}

describe('/api/projects (S-0080)', () => {
	// These fake flais carry no release stamp; signing is agent.test.ts's (S-0237).
	beforeEach(() => void registry(process.env, { allowUnsigned: true }));
	afterEach(() => {
		vi.restoreAllMocks();
		resetAgent();
	});

	it('connect resolves only once the registry has taken the flai up, however late (I-0600)', async () => {
		const adopt = AgentHub.prototype.adopt;
		vi.spyOn(AgentHub.prototype, 'adopt').mockImplementation(async function (
			this: AgentHub,
			...args
		) {
			await new Promise((r) => setTimeout(r, 300)); // a loaded host
			return adopt.apply(this, args);
		});
		const server = http.createServer();
		server.on('upgrade', (req, socket, head) =>
			(registry() as unknown as AgentRegistry).handleUpgrade(req, socket, head)
		);
		await new Promise<void>((r) => server.listen(0, '127.0.0.1', r));
		const port = (server.address() as AddressInfo).port;
		const flai = await connect(`ws://127.0.0.1:${port}/agent`, () => ({}), {
			key: 'harbour',
			name: 'Harbour'
		});
		try {
			expect(registry().peek('harbour')?.status().connected).toBe(true);
		} finally {
			flai.terminate();
			server.close();
		}
	});

	it('connect rejects, naming the project, when the registry never takes the flai up (I-0600)', async () => {
		vi.spyOn(AgentHub.prototype, 'adopt').mockResolvedValue(false);
		const server = http.createServer();
		server.on('upgrade', (req, socket, head) =>
			(registry() as unknown as AgentRegistry).handleUpgrade(req, socket, head)
		);
		await new Promise<void>((r) => server.listen(0, '127.0.0.1', r));
		const port = (server.address() as AddressInfo).port;
		try {
			await expect(
				connect(
					`ws://127.0.0.1:${port}/agent`,
					() => ({}),
					{ key: 'harbour', name: 'Harbour' },
					{ protocol: 1 },
					300
				)
			).rejects.toThrow('project "harbour"');
		} finally {
			server.close();
		}
	});

	it('is empty when nothing has connected', async () => {
		const body = await (await GET({} as never)).json();
		expect(body.projects).toEqual([]);
	});

	it('lists every project the registry knows, connected or not, without a glance for one not connected', async () => {
		registry().hub('harbour');
		const body = await (await GET({} as never)).json();
		const row = body.projects.find((p: { key: string }) => p.key === 'harbour');
		expect(row).toMatchObject({ key: 'harbour', connected: false });
		expect(row.review).toBeUndefined();
	});

	it('gives each connected project a glance: stories in review, threads awaiting, an agent attending', async () => {
		const server = http.createServer();
		server.on('upgrade', (req, socket, head) =>
			(registry() as unknown as AgentRegistry).handleUpgrade(req, socket, head)
		);
		await new Promise<void>((r) => server.listen(0, '127.0.0.1', r));
		const port = (server.address() as AddressInfo).port;
		const answer = (method: string) => {
			if (method === 'board.get')
				return { columns: { review: [{ type: 'story' }, { type: 'story' }, { type: 'task' }] } };
			if (method === 'inbox.designer') return { counts: { thread: 2 } };
			if (method === 'agent.status') return { state: { running: { story: 'S-0001' } } };
			return {};
		};
		const flai = await connect(`ws://127.0.0.1:${port}/agent`, answer, {
			key: 'harbour',
			name: 'Harbour'
		});
		try {
			const body = await (await GET({} as never)).json();
			const row = body.projects.find((p: { key: string }) => p.key === 'harbour');
			expect(row).toMatchObject({
				connected: true,
				review: 2, // the task in the review column does not count
				threadsAwaiting: 2,
				agentAttending: true
			});
		} finally {
			flai.terminate();
			server.close();
		}
	});

	it('a project whose flai does not answer shows without its glance, and does not hold up another’s', async () => {
		const server = http.createServer();
		server.on('upgrade', (req, socket, head) =>
			(registry() as unknown as AgentRegistry).handleUpgrade(req, socket, head)
		);
		await new Promise<void>((r) => server.listen(0, '127.0.0.1', r));
		const port = (server.address() as AddressInfo).port;
		const stalled = await connect(`ws://127.0.0.1:${port}/agent`, () => undefined, {
			key: 'stalled',
			name: 'Stalled'
		});
		const fine = await connect(
			`ws://127.0.0.1:${port}/agent`,
			(method) =>
				method === 'board.get'
					? { columns: {} }
					: method === 'inbox.designer'
						? { counts: {} }
						: { state: {} },
			{ key: 'fine', name: 'Fine' }
		);
		try {
			const started = Date.now();
			const body = await (await GET({} as never)).json();
			const elapsed = Date.now() - started;
			const stalledRow = body.projects.find((p: { key: string }) => p.key === 'stalled');
			const fineRow = body.projects.find((p: { key: string }) => p.key === 'fine');
			expect(stalledRow).toMatchObject({ connected: true });
			expect(stalledRow.review).toBeUndefined();
			expect(fineRow).toMatchObject({ connected: true, review: 0, threadsAwaiting: 0 });
			// both projects were asked at once, on the glance route's own short timeout, not flai's
			// usual 15s default: the whole call returns in a few seconds, not one project's timeout
			// added to another's.
			expect(elapsed).toBeLessThan(10000);
		} finally {
			stalled.terminate();
			fine.terminate();
			server.close();
		}
	}, 15000);

	it('serves calls made at once side by side, not one after another (S-0186)', async () => {
		const server = http.createServer();
		server.on('upgrade', (req, socket, head) =>
			(registry() as unknown as AgentRegistry).handleUpgrade(req, socket, head)
		);
		await new Promise<void>((r) => server.listen(0, '127.0.0.1', r));
		const port = (server.address() as AddressInfo).port;
		const GLANCE = ['board.get', 'inbox.designer', 'agent.status'];
		const CALLS = 3;
		let asking = 0;
		let release = () => {};
		const allIn = new Promise<void>((r) => (release = r));
		// a flai that holds every glance ask until those of all the calls are in, so that calls
		// served one after another never get an answer; settings.get, which each call asks too, is
		// answered at once
		const holding = async (method: string) => {
			if (!GLANCE.includes(method)) return {};
			if (++asking === CALLS * GLANCE.length) release();
			await allIn;
			return method === 'board.get' ? { columns: {} } : {};
		};
		const flai = await connect(`ws://127.0.0.1:${port}/agent`, holding, {
			key: 'harbour',
			name: 'Harbour'
		});
		try {
			const calls = Array.from({ length: CALLS }, () => GET({} as never));
			// a call that ends before every ask is in gave up on its answers: the calls were not
			// side by side
			await Promise.race([allIn, ...calls]);
			expect(asking).toBeGreaterThanOrEqual(CALLS * GLANCE.length);
			for (const call of calls) {
				const body = await (await call).json();
				expect(body.projects[0]).toMatchObject({ key: 'harbour', review: 0, threadsAwaiting: 0 });
			}
		} finally {
			release();
			flai.terminate();
			server.close();
		}
	});

	it('adds what flai serve serves: a served project not connected carries why, and one never connected here is listed (S-0122)', async () => {
		const server = http.createServer();
		server.on('upgrade', (req, socket, head) =>
			(registry() as unknown as AgentRegistry).handleUpgrade(req, socket, head)
		);
		await new Promise<void>((r) => server.listen(0, '127.0.0.1', r));
		const port = (server.address() as AddressInfo).port;
		registry().hub('quay'); // named here once, not connected now
		const answer = (method: string) => {
			if (method === 'settings.get')
				return {
					host: {
						projects: {
							running: true,
							served: [
								{
									key: 'harbour',
									name: 'Harbour',
									root: '/r/harbour',
									state: 'connected',
									settings: true
								},
								{
									key: 'quay',
									name: 'Quay',
									root: '/r/quay',
									state: 'not-connected',
									last_error: 'dial: connection refused',
									settings: true
								},
								{
									key: 'dock',
									name: 'Dock',
									root: '/r/dock',
									state: 'unavailable',
									reason: 'no system-flow.yaml',
									settings: true
								}
							],
							unserved: [
								{
									key: 'loci',
									name: 'loci',
									root: '/i/loci',
									reason: 'not registered',
									settings: true
								}
							]
						}
					}
				};
			if (method === 'board.get') return { columns: {} };
			if (method === 'inbox.designer') return { counts: {} };
			return { state: {} };
		};
		const flai = await connect(`ws://127.0.0.1:${port}/agent`, answer, {
			key: 'harbour',
			name: 'Harbour'
		});
		try {
			const body = await (await GET({} as never)).json();
			const rows = Object.fromEntries(
				body.projects.map((p: { key: string }) => [p.key, p])
			) as Record<string, Record<string, unknown>>;
			expect(Object.keys(rows)).toEqual(['dock', 'harbour', 'quay']); // not loci: it is not served
			expect(rows.harbour).toMatchObject({ connected: true, served: true });
			expect(rows.harbour.lastError).toBeUndefined();
			expect(rows.quay).toMatchObject({
				connected: false,
				served: true,
				lastError: 'dial: connection refused'
			});
			expect(rows.dock).toMatchObject({
				name: 'Dock',
				connected: false,
				served: true,
				lastError: 'no system-flow.yaml'
			});
		} finally {
			flai.terminate();
			server.close();
		}
	});

	it('without a connected project to ask, lists what the registry knows, none of it marked served', async () => {
		registry().hub('quay');
		const body = await (await GET({} as never)).json();
		expect(body.projects).toEqual([{ key: 'quay', name: 'quay', connected: false }]);
	});

	it('says per project whether its flai is signed, and lists a refused one with the reason (S-0237)', async () => {
		// a release key the test makes stands in for the embedded one; a flai without a stamp is
		// still served, marked unsigned, and one whose stamp does not verify is refused either way
		const { publicKey, privateKey } = generateKeyPairSync('ec', { namedCurve: 'P-256' });
		const pem = publicKey.export({ type: 'spki', format: 'pem' }).toString();
		const statement = 'flai 9.9.9 abc1234';
		const signature = sign('sha256', Buffer.from(statement), privateKey).toString('base64');
		resetAgent();
		registry(process.env, { allowUnsigned: true, peerKeys: [pem] });
		const server = http.createServer();
		server.on('upgrade', (req, socket, head) =>
			(registry() as unknown as AgentRegistry).handleUpgrade(req, socket, head)
		);
		await new Promise<void>((r) => server.listen(0, '127.0.0.1', r));
		const url = `ws://127.0.0.1:${(server.address() as AddressInfo).port}/agent`;
		const answer = (method: string) => (method === 'board.get' ? { columns: {} } : {});
		const signedFlai = await connect(
			url,
			answer,
			{ key: 'harbour', name: 'Harbour' },
			{ protocol: PROTOCOL, release: { statement, signature } }
		);
		const unsignedFlai = await connect(url, answer, { key: 'pier', name: 'Pier' });
		const code = await refused(
			url,
			{ key: 'quay', name: 'Quay' },
			{ protocol: PROTOCOL, release: { statement: 'flai 9.9.8 abc1234', signature } }
		);
		try {
			expect(code).toBe(CLOSE_UNSIGNED);
			const body = await (await GET({} as never)).json();
			const rows = Object.fromEntries(
				body.projects.map((p: { key: string }) => [p.key, p])
			) as Record<string, Record<string, unknown>>;
			expect(Object.keys(rows)).toEqual(['harbour', 'pier', 'quay']);
			expect(rows.harbour).toMatchObject({ connected: true, signed: true });
			expect(rows.harbour.refused).toBeUndefined();
			expect(rows.pier).toMatchObject({ connected: true, signed: false });
			expect(rows.quay).toMatchObject({
				key: 'quay',
				connected: false,
				refused: { reason: 'invalid signature', flai: '9.9.8' }
			});
			expect(rows.quay.signed).toBeUndefined();
			expect(Date.parse(String((rows.quay.refused as { at: string }).at))).not.toBeNaN();
		} finally {
			signedFlai.terminate();
			unsignedFlai.terminate();
			server.close();
		}
	});

	it('names per project the sides FLAIOVER_ALLOW_UNSIGNED let through unsigned, and none for a signed pair (S-0239)', async () => {
		const { publicKey, privateKey } = generateKeyPairSync('ec', { namedCurve: 'P-256' });
		const pem = publicKey.export({ type: 'spki', format: 'pem' }).toString();
		const statement = 'flai 9.9.9 abc1234';
		const signature = sign('sha256', Buffer.from(statement), privateKey).toString('base64');
		const stamped = { protocol: PROTOCOL, release: { statement, signature } };
		const answer = (method: string) => (method === 'board.get' ? { columns: {} } : {});
		const cleanup: (() => void)[] = [];

		/** The rows /api/projects gives with a signed and an unsigned flai connected, the dashboard's
		 * own build stamped or not. */
		async function rowsWith(dashboard: { statement: string; signature: string } | null) {
			resetAgent();
			registry(process.env, { allowUnsigned: true, peerKeys: [pem], stamp: dashboard });
			const server = http.createServer();
			server.on('upgrade', (req, socket, head) =>
				(registry() as unknown as AgentRegistry).handleUpgrade(req, socket, head)
			);
			await new Promise<void>((r) => server.listen(0, '127.0.0.1', r));
			const url = `ws://127.0.0.1:${(server.address() as AddressInfo).port}/agent`;
			const signedFlai = await connect(url, answer, { key: 'harbour', name: 'Harbour' }, stamped);
			const unsignedFlai = await connect(url, answer, { key: 'pier', name: 'Pier' });
			cleanup.push(() => {
				signedFlai.terminate();
				unsignedFlai.terminate();
				server.close();
			});
			const body = await (await GET({} as never)).json();
			return Object.fromEntries(body.projects.map((p: { key: string }) => [p.key, p])) as Record<
				string,
				Record<string, unknown>
			>;
		}

		try {
			const stampedBuild = await rowsWith({ statement: 'flaiover 9.9.9 abc1234', signature: 'x' });
			expect(stampedBuild.harbour).toMatchObject({ connected: true, signed: true });
			expect('unsigned' in stampedBuild.harbour).toBe(false); // a signed pair says nothing of it
			expect(stampedBuild.pier).toMatchObject({
				connected: true,
				signed: false,
				unsigned: ['flai']
			});

			const unstampedBuild = await rowsWith(null);
			expect(unstampedBuild.harbour).toMatchObject({
				connected: true,
				signed: true,
				unsigned: ['dashboard']
			});
			expect(unstampedBuild.pier).toMatchObject({
				connected: true,
				signed: false,
				unsigned: ['flai', 'dashboard']
			});
		} finally {
			for (const f of cleanup) f();
		}
	});
});
