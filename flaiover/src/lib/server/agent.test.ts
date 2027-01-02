import { afterEach, describe, expect, it, vi } from 'vitest';
import http from 'node:http';
import { generateKeyPairSync, sign, type KeyObject } from 'node:crypto';
import { mkdtempSync, writeFileSync } from 'node:fs';
import type { AddressInfo } from 'node:net';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import WebSocket from 'ws';
import {
	AgentError,
	AgentRegistry,
	AgentHub,
	ANALYZER,
	ASSISTANT,
	CLOSE_HELD,
	CLOSE_UNSIGNED,
	CURATOR,
	DELEGATE,
	heldBudget,
	METHODS,
	ORCHESTRATOR,
	PROTOCOL,
	proof,
	REQUIRED_METHODS,
	registry as processRegistry,
	releaseBringing,
	resetAgent,
	tooOld,
	tooOldNeed,
	type RegistryOptions
} from './agent';
import { log } from './log';

const KEY = 'agent-credential-for-tests';

// S-0237: every flai here sends a stamp signed by a release key the test makes, and the registry is
// given that key in place of the embedded one, so a flai is signed unless a test says otherwise.
function keyPair() {
	const { publicKey, privateKey } = generateKeyPairSync('ec', { namedCurve: 'P-256' });
	return { pem: publicKey.export({ type: 'spki', format: 'pem' }).toString(), privateKey };
}
const release = keyPair();
const other = keyPair();
function stamp(statement: string, key: KeyObject = release.privateKey) {
	return { statement, signature: sign('sha256', Buffer.from(statement), key).toString('base64') };
}
const SIGNED = stamp('flai 9.9.9 abc1234');
const DASHBOARD = stamp('flaiover 1.2.3 def5678');

/** What is wrong with a table of methods and releases kept as METHODS is, each naming its method. */
function tableFaults(table: Readonly<Record<string, string>>): string[] {
	const methods = Object.keys(table);
	return methods.flatMap((method, i) => {
		const faults: string[] = [];
		const above = methods[i - 1];
		if (above > method) faults.push(`${method} is out of order: it goes before ${above}`);
		if (table[method] && !/^\d+\.\d+\.\d+$/.test(table[method]))
			faults.push(`${method} has the release "${table[method]}", which is not three numbers`);
		return faults;
	});
}

type Flai = {
	ws: WebSocket;
	requests: Record<string, unknown>[];
	closed: Promise<number>;
	/** The dashboard's answer to hello. */
	hello?: Record<string, unknown>;
};

/** How long a wait for the dashboard's side may take on a loaded host: less than vitest's own 5 s, so
 * that a wait that fails says what it waited for. */
const WAIT_MS = 4000;

/** Each registry serve has put on a server, by the URL its flai dial: connect and sayHello wait for
 * what the registry has done, which on a loaded host can come after what flai sees (I-0584). */
const served = new Map<string, AgentRegistry>();

/** Waits until check passes: what the dashboard's side does comes in its own time. */
const eventually = (check: () => void) => vi.waitFor(check, { timeout: WAIT_MS, interval: 5 });

/** Waits until the hub has let its flai go, which can be after flai has seen the connection close. */
const gone = (hub: AgentHub) => eventually(() => expect(hub.status().connected).toBe(false));

/** Waits until the dashboard has handled everything flai has sent it: its socket handles a connection's
 * frames in order, so the pong to a ping sent last says so, dropped messages among them. */
function handled(flai: Flai): Promise<void> {
	return new Promise((resolve, reject) => {
		flai.ws.once('pong', () => resolve());
		void flai.closed.then((code) =>
			reject(new Error(`the connection closed with ${code} before the dashboard answered a ping`))
		);
		flai.ws.ping();
	});
}

/** A registry on a real HTTP server, the way server.js wires it. */
async function serve(registry: AgentRegistry) {
	const server = http.createServer((_req, res) => res.end('ok'));
	server.on('upgrade', (req, socket, head) => registry.handleUpgrade(req, socket, head));
	await new Promise<void>((r) => server.listen(0, '127.0.0.1', r));
	const port = (server.address() as AddressInfo).port;
	const url = `ws://127.0.0.1:${port}/agent`;
	served.set(url, registry);
	return { server, url, port };
}

/** The flai end of the handshake, with the key it believes in, for the named project. Resolves once the
 * project's hub has a flai, or once this one's connection has closed, as a refused one's does, and
 * rejects when neither comes within ms. A project whose last flai has just gone has one until its hub
 * has let it go: wait for gone before connecting the next. */
function connect(
	url: string,
	key: string,
	answer: (m: { id: number; method: string; params: Record<string, unknown> }) => unknown = () => ({
		name: 'Harbour'
	}),
	headers: Record<string, string> = {},
	methods: string[] = REQUIRED_METHODS,
	project: { key: string; name: string } = { key: 'harbour', name: 'Harbour' },
	extra: Record<string, unknown> = {},
	ms = WAIT_MS
): Promise<Flai> {
	return new Promise((resolve, reject) => {
		const ws = new WebSocket(url, { headers });
		const flai: Flai = {
			ws,
			requests: [],
			closed: new Promise((r) => ws.on('close', (code) => r(code)))
		};
		const registry = served.get(url);
		const settle = () => {
			clearTimeout(timer);
			registry?.off('connected', onConnected);
		};
		const done = () => {
			settle();
			resolve(flai);
		};
		const fail = (err: Error) => {
			settle();
			reject(err);
			ws.terminate();
		};
		const onConnected = (key: string) => {
			if (key === project.key) done();
		};
		const timer = setTimeout(
			() =>
				fail(
					new Error(
						`the registry neither took up project "${project.key}" nor closed its flai in ${ms} ms`
					)
				),
			ms
		);
		const mine = 'c'.repeat(32);
		let proven = false;
		ws.on('open', () =>
			ws.send(
				JSON.stringify({
					jsonrpc: '2.0',
					id: 'hello',
					method: 'hello',
					params: {
						protocol: PROTOCOL,
						nonce: mine,
						flai: '9.9.9',
						project,
						methods,
						release: SIGNED,
						...extra
					}
				})
			)
		);
		ws.on('message', (data) => {
			const m = JSON.parse(data.toString());
			if (!proven) {
				proven = true;
				flai.hello = m.result;
				if (m.result.proof !== proof(KEY, 'dashboard', mine, m.result.nonce))
					return fail(new Error('the dashboard did not prove itself'));
				ws.send(
					JSON.stringify({
						jsonrpc: '2.0',
						method: 'hello.prove',
						params: { proof: proof(key, 'flai', m.result.nonce, mine) }
					})
				);
				// peek, not hub, which would make the project known
				if (registry?.peek(project.key)?.status().connected) done();
				else registry?.on('connected', onConnected);
				return;
			}
			flai.requests.push(m);
			if (m.method === '$/cancel') return;
			const result = answer(m);
			if (result !== undefined) ws.send(JSON.stringify({ jsonrpc: '2.0', id: m.id, result }));
		});
		ws.on('close', done);
		ws.on('error', fail);
		ws.on('unexpected-response', (_req, res) => fail(new Error(`status ${res.statusCode}`)));
	});
}

/** A flai that only says hello, as a refused one gets no further: how the dashboard closed, and
 * everything it sent first. No release stamp unless params gives one. Resolves once the registry no
 * longer counts a connection as unproven: it refuses one more than its limit with 429. */
async function sayHello(
	url: string,
	params: Record<string, unknown>
): Promise<{ code: number; reason: string; messages: unknown[] }> {
	const registry = served.get(url) as unknown as { unproven: number };
	const refused = await new Promise<{ code: number; reason: string; messages: unknown[] }>(
		(resolve, reject) => {
			const ws = new WebSocket(url);
			const messages: unknown[] = [];
			ws.on('open', () =>
				ws.send(
					JSON.stringify({
						jsonrpc: '2.0',
						id: 'hello',
						method: 'hello',
						params: {
							protocol: PROTOCOL,
							nonce: 'c'.repeat(32),
							flai: '9.9.9',
							project: { key: 'harbour', name: 'Harbour' },
							methods: REQUIRED_METHODS,
							...params
						}
					})
				)
			);
			ws.on('message', (data) => messages.push(JSON.parse(data.toString())));
			ws.on('close', (code, reason) => resolve({ code, reason: reason.toString(), messages }));
			ws.on('error', reject);
		}
	);
	await eventually(() => expect(registry.unproven).toBe(0));
	return refused;
}

/** A loaded host: the dashboard's side hears each connection close ms after it has closed. */
function hearClosesLate(ms: number) {
	const registry = AgentRegistry.prototype as unknown as { handshake(ws: WebSocket): void };
	const handshake = registry.handshake;
	vi.spyOn(registry, 'handshake').mockImplementation(function (this: AgentRegistry, ws) {
		const emit = ws.emit.bind(ws) as (event: string | symbol, ...args: unknown[]) => boolean;
		ws.emit = (event: string | symbol, ...args: unknown[]) => {
			if (event !== 'close') return emit(event, ...args);
			setTimeout(() => emit(event, ...args), ms);
			return true;
		};
		handshake.call(this, ws);
	});
}

describe('AgentRegistry and AgentHub', () => {
	const cleanup: (() => void)[] = [];
	afterEach(() => {
		for (const f of cleanup.splice(0)) f();
		vi.restoreAllMocks();
	});
	async function setup(opt: RegistryOptions = {}) {
		const registry = new AgentRegistry(KEY, { peerKeys: [release.pem], stamp: DASHBOARD, ...opt });
		const s = await serve(registry);
		cleanup.push(() => {
			registry.close();
			s.server.close();
		});
		return { registry, hub: registry.hub('harbour'), ...s };
	}

	// I-0584: the dashboard's side can hear of a close, and take a flai up, after flai has gone on.
	it('connect resolves only once the registry has taken the flai up, however late (I-0584)', async () => {
		const adopt = AgentHub.prototype.adopt;
		vi.spyOn(AgentHub.prototype, 'adopt').mockImplementation(async function (
			this: AgentHub,
			...args
		) {
			await new Promise((r) => setTimeout(r, 300)); // a loaded host
			return adopt.apply(this, args);
		});
		const { hub, url } = await setup();
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		expect(hub.status().connected).toBe(true);
	});

	it('connect rejects, naming the project, when the registry never takes the flai up (I-0584)', async () => {
		vi.spyOn(AgentHub.prototype, 'adopt').mockResolvedValue(false);
		const { url } = await setup();
		await expect(
			connect(url, KEY, undefined, {}, REQUIRED_METHODS, undefined, {}, 300)
		).rejects.toThrow('neither took up project "harbour" nor closed its flai in 300 ms');
	});

	it('sayHello resolves only once the registry has let the connection go, so none in a row is refused with 429 (I-0584)', async () => {
		hearClosesLate(300);
		const { url } = await setup({ maxUnproven: 2 });
		for (let i = 0; i < 3; i++) expect((await sayHello(url, {})).code).toBe(CLOSE_UNSIGNED);
	});

	it('a candidate that closed leaves the list once its hub hears of it, however late (I-0584)', async () => {
		hearClosesLate(300);
		const { registry, url } = await setup();
		const offered = await connect(
			url,
			KEY,
			undefined,
			{},
			['import.preview', 'import.run'],
			{ key: 'import-widget', name: 'widget' },
			{ kind: 'candidate' }
		);
		offered.ws.terminate();
		await offered.closed;
		expect(registry.list().map((p) => p.key)).toEqual(['harbour', 'import-widget']);
		await eventually(() => expect(registry.list().map((p) => p.key)).toEqual(['harbour']));
	});

	it('says 503 until a flai has proven itself, then asks it named methods for its project', async () => {
		const { hub, url } = await setup();
		expect(hub.status()).toEqual({ configured: true, connected: false });
		await expect(hub.ask('project.info')).rejects.toMatchObject({ status: 503 });

		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		expect(hub.status()).toMatchObject({
			connected: true,
			flai: '9.9.9',
			serves: { key: 'harbour', name: 'Harbour' }
		});
		await expect(hub.ask('project.info')).resolves.toEqual({ name: 'Harbour' });
		expect(flai.requests[0]).toMatchObject({
			method: 'project.info',
			params: { project: 'harbour' }
		});
	});

	it("sends the channel's project key over any project a call's params carry (S-0448)", async () => {
		const { hub, url } = await setup();
		const flai = await connect(url, KEY, () => ({ projects: [] }));
		cleanup.push(() => flai.ws.terminate());
		await hub.ask('components.list', { project: 'flaiover', story: 'S-0448' });
		expect(flai.requests[0]).toMatchObject({ method: 'components.list' });
		expect(flai.requests[0].params).toEqual({ project: 'harbour', story: 'S-0448' });
	});

	it('serves nothing to a connection that cannot prove the credential', async () => {
		const { hub, url } = await setup();
		const flai = await connect(url, 'some-other-key');
		expect(await flai.closed).toBe(4401);
		expect(hub.status().connected).toBe(false);
	});

	it('refuses a browser: any Origin header, and any other path', async () => {
		const { url, port } = await setup();
		await expect(connect(url, KEY, undefined, { Origin: 'http://127.0.0.1' })).rejects.toThrow(
			'status 403'
		);
		await expect(connect(`ws://127.0.0.1:${port}/elsewhere`, KEY)).rejects.toThrow('status 404');
	});

	it('closes a proven connection that names no project', async () => {
		const { url } = await setup();
		const flai = await connect(url, KEY, undefined, {}, REQUIRED_METHODS, { key: '', name: '' });
		expect(await flai.closed).toBe(4400);
	});

	it('is 503 for everyone when the dashboard was given no credential', async () => {
		const registry = new AgentRegistry(null);
		const s = await serve(registry);
		cleanup.push(() => {
			registry.close();
			s.server.close();
		});
		expect(registry.hub('harbour').status()).toEqual({ configured: false, connected: false });
		expect(registry.configured()).toBe(false);
		await expect(connect(s.url, KEY)).rejects.toThrow('status 503');
	});

	it('fails the request in flight when flai goes away, and the next one at once', async () => {
		const { hub, url } = await setup();
		const flai = await connect(url, KEY, () => undefined); // never answers
		const asked = hub.ask('project.info');
		await eventually(() => expect(flai.requests).toHaveLength(1));
		flai.ws.terminate();
		await expect(asked).rejects.toMatchObject({ status: 502 });
		await expect(hub.ask('project.info')).rejects.toBeInstanceOf(AgentError);
		expect(hub.status().connected).toBe(false);
	});

	it('gives up on a method that is not answered, and tells flai to cancel it', async () => {
		const { hub, url } = await setup();
		const flai = await connect(url, KEY, () => undefined);
		cleanup.push(() => flai.ws.terminate());
		await expect(hub.ask('project.info', {}, 50)).rejects.toMatchObject({ status: 504 });
		await eventually(() => expect(flai.requests.at(-1)).toMatchObject({ method: '$/cancel' }));
	});

	it('passes on the error flai answers with', async () => {
		const { hub, url } = await setup();
		const flai = await connect(url, KEY, () => undefined);
		cleanup.push(() => flai.ws.terminate());
		flai.ws.on('message', (data) => {
			const m = JSON.parse(data.toString());
			if (m.id)
				flai.ws.send(
					JSON.stringify({
						jsonrpc: '2.0',
						id: m.id,
						error: { code: -32601, message: 'flai offers no method shell.run' }
					})
				);
		});
		await expect(hub.ask('shell.run')).rejects.toMatchObject({
			status: 502,
			code: -32601,
			message: 'flai offers no method shell.run'
		});
	});

	it('refuses a newer proven connection while the one the project has answers (S-0184)', async () => {
		const { hub, url } = await setup();
		const first = await connect(url, KEY, () => ({ from: 'first' }));
		cleanup.push(() => first.ws.terminate());
		const second = await connect(url, KEY, () => ({ from: 'second' }));
		cleanup.push(() => second.ws.terminate());
		expect(await second.closed).toBe(CLOSE_HELD);
		expect(first.ws.readyState).toBe(WebSocket.OPEN);
		await expect(hub.ask('project.info')).resolves.toEqual({ from: 'first' });
	});

	it('replaces the one the project has when it does not answer (S-0184)', async () => {
		const { hub, url } = await setup({ probeMs: 120 });
		const first = await connect(url, KEY, () => ({ from: 'first' }));
		cleanup.push(() => first.ws.terminate());
		// A frozen process: the socket stays open and nothing answers, pongs included.
		(
			first.ws as unknown as { _receiver: { removeAllListeners: (e: string) => void } }
		)._receiver.removeAllListeners('ping');
		const changed: string[] = [];
		hub.on('change', (path: string) => changed.push(path));
		const second = await connect(url, KEY, () => ({ from: 'second' }));
		cleanup.push(() => second.ws.terminate());
		// sent while it is still being judged: kept, and handled once it is adopted
		second.ws.send(
			JSON.stringify({ jsonrpc: '2.0', method: 'change', params: { path: 'wip/kanban/board.md' } })
		);
		expect(changed).toEqual([]);
		await eventually(() => expect(changed).toEqual(['wip/kanban/board.md']));
		expect(second.ws.readyState).toBe(WebSocket.OPEN);
		await expect(hub.ask('project.info')).resolves.toEqual({ from: 'second' });
		first.ws.terminate();
		expect(await first.closed).not.toBe(CLOSE_HELD);
	});

	it('judges two newer connections in turn, and refuses both while the holder answers', async () => {
		const { hub, url } = await setup();
		const first = await connect(url, KEY, () => ({ from: 'first' }));
		cleanup.push(() => first.ws.terminate());
		const [second, third] = await Promise.all([
			connect(url, KEY, () => ({ from: 'second' })),
			connect(url, KEY, () => ({ from: 'third' }))
		]);
		cleanup.push(
			() => second.ws.terminate(),
			() => third.ws.terminate()
		);
		expect(await second.closed).toBe(CLOSE_HELD);
		expect(await third.closed).toBe(CLOSE_HELD);
		await expect(hub.ask('project.info')).resolves.toEqual({ from: 'first' });
	});

	it('adopts a newer connection at once when the one the project had has closed', async () => {
		const { hub, url } = await setup();
		const first = await connect(url, KEY, () => ({ from: 'first' }));
		first.ws.close();
		await first.closed;
		await gone(hub);
		const second = await connect(url, KEY, () => ({ from: 'second' }));
		cleanup.push(() => second.ws.terminate());
		await expect(hub.ask('project.info')).resolves.toEqual({ from: 'second' });
	});

	it('marks a flai that stops answering pings as gone', async () => {
		const { hub, url } = await setup({ pingMs: 40 });
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		// A frozen process: the socket stays open and nothing answers, pongs included.
		flai.ws.pong = () => {};
		(
			flai.ws as unknown as { _receiver: { removeAllListeners: (e: string) => void } }
		)._receiver.removeAllListeners('ping');
		await gone(hub);
	});

	it("passes on flai's word that a file changed, and says when a flai has connected", async () => {
		const { hub, url } = await setup();
		const events: string[] = [];
		hub.on('connected', () => events.push('connected'));
		hub.on('gone', () => events.push('gone'));
		hub.on('change', (path: string) => events.push(path));
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		flai.ws.send(
			JSON.stringify({
				jsonrpc: '2.0',
				method: 'change',
				params: { project: 'harbour', path: 'wip/kanban/stories/S-0001-a.md' }
			})
		);
		// not a path, and not a notification: neither is announced
		flai.ws.send(JSON.stringify({ jsonrpc: '2.0', method: 'change', params: { path: 7 } }));
		flai.ws.send(
			JSON.stringify({ jsonrpc: '2.0', id: 99, method: 'change', params: { path: 'x' } })
		);
		await handled(flai);
		expect(events).toEqual(['connected', 'wip/kanban/stories/S-0001-a.md']);
		flai.ws.terminate();
		await eventually(() => expect(events.at(-1)).toBe('gone'));
	});

	// S-0154: an agent starting or ending changes no file, and flai serve says so of itself.
	it("passes on flai serve's word that a story's agent started or ended", async () => {
		const { hub, url } = await setup();
		const stories: string[] = [];
		hub.on('agent', (story: string) => stories.push(story));
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		flai.ws.send(
			JSON.stringify({
				jsonrpc: '2.0',
				method: 'agent',
				params: { project: 'harbour', story: 'S-0154' }
			})
		);
		// S-0208: the planner for an epic, which names the item in place of the story
		flai.ws.send(
			JSON.stringify({
				jsonrpc: '2.0',
				method: 'agent',
				params: { project: 'harbour', item: 'E-0016' }
			})
		);
		// S-0218: the project's orchestrator, which names neither and has the role orchestrate
		flai.ws.send(
			JSON.stringify({
				jsonrpc: '2.0',
				method: 'agent',
				params: { project: 'harbour', role: 'orchestrate' }
			})
		);
		// S-0228: the project's analyzer, with the role analyze
		flai.ws.send(
			JSON.stringify({
				jsonrpc: '2.0',
				method: 'agent',
				params: { project: 'harbour', role: 'analyze' }
			})
		);
		// S-0420: the project's curator, with the role curate; a role the project defines, by its
		// name on no item, and by its item on one
		flai.ws.send(
			JSON.stringify({
				jsonrpc: '2.0',
				method: 'agent',
				params: { project: 'harbour', role: 'curate' }
			})
		);
		// S-0991: a turn of the project's assistant, with the role assist, so its page reads its runs
		flai.ws.send(
			JSON.stringify({
				jsonrpc: '2.0',
				method: 'agent',
				params: { project: 'harbour', role: 'assist' }
			})
		);
		// S-1141: the project's delegate, which flai serve names as it does a role the project defines
		flai.ws.send(
			JSON.stringify({
				jsonrpc: '2.0',
				method: 'agent',
				params: { project: 'harbour', role: 'decide', name: 'delegate' }
			})
		);
		flai.ws.send(
			JSON.stringify({
				jsonrpc: '2.0',
				method: 'agent',
				params: { project: 'harbour', role: 'review', name: 'reviewer' }
			})
		);
		flai.ws.send(
			JSON.stringify({
				jsonrpc: '2.0',
				method: 'agent',
				params: { project: 'harbour', role: 'review', name: 'reviewer', item: 'S-0420' }
			})
		);
		// not a story, not a role the dashboard knows, and not a notification: none is announced
		flai.ws.send(JSON.stringify({ jsonrpc: '2.0', method: 'agent', params: { story: 7 } }));
		flai.ws.send(
			JSON.stringify({ jsonrpc: '2.0', method: 'agent', params: { project: 'harbour', role: 'x' } })
		);
		flai.ws.send(
			JSON.stringify({ jsonrpc: '2.0', id: 98, method: 'agent', params: { story: 'S-1' } })
		);
		await handled(flai);
		expect(stories).toEqual([
			'S-0154',
			'E-0016',
			ORCHESTRATOR,
			ANALYZER,
			CURATOR,
			ASSISTANT,
			DELEGATE,
			'reviewer',
			'S-0420'
		]);
	});

	// S-0867: a rebase and resolve job's steps change no file, and flai serve says so of itself.
	it("passes on flai serve's word that a story's rebase and resolve job moved, by its project", async () => {
		const { registry, hub, url } = await setup();
		const steps: string[] = [];
		hub.on('resolve', (story: string, step: string) => steps.push(`${story} ${step}`));
		const projects: string[] = [];
		registry.on('resolve', (key: string, story: string, step: string) =>
			projects.push(`${key} ${story} ${step}`)
		);
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		const send = (m: object) => flai.ws.send(JSON.stringify({ jsonrpc: '2.0', ...m }));
		send({ method: 'resolve', params: { project: 'harbour', story: 'S-0867', step: 'rebase' } });
		send({ method: 'resolve', params: { project: 'harbour', story: 'S-0867', step: 'close-out' } });
		send({
			method: 'resolve',
			params: {
				project: 'harbour',
				story: 'S-0867',
				step: 'ended',
				verdict: 'passed',
				outcome: 'merged'
			}
		});
		// not a story, and not a notification: none is announced
		send({ method: 'resolve', params: { project: 'harbour', story: 7, step: 'rebase' } });
		send({ id: 97, method: 'resolve', params: { story: 'S-1', step: 'rebase' } });
		await handled(flai);
		expect(steps).toEqual(['S-0867 rebase', 'S-0867 close-out', 'S-0867 ended']);
		expect(projects).toEqual([
			'harbour S-0867 rebase',
			'harbour S-0867 close-out',
			'harbour S-0867 ended'
		]);
	});

	// ADR-0357 §2: a kluster job and a checks run start, move on, and end outside the project's files.
	it("passes on flai serve's word that a kluster job or a checks run moved, by its project", async () => {
		const { registry, hub, url } = await setup();
		const heard: string[] = [];
		hub.on('kluster', (story: string, kind: string, step: string) =>
			heard.push(`kluster ${story} ${kind} ${step}`)
		);
		hub.on('checks', (story: string, step: string) => heard.push(`checks ${story} ${step}`));
		const projects: string[] = [];
		registry.on('kluster', (key: string, story: string, kind: string, step: string) =>
			projects.push(`${key} kluster ${story} ${kind} ${step}`)
		);
		registry.on('checks', (key: string, story: string, step: string) =>
			projects.push(`${key} checks ${story} ${step}`)
		);
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		const send = (m: object) => flai.ws.send(JSON.stringify({ jsonrpc: '2.0', ...m }));
		const deploy = { project: 'harbour', kind: 'deploy', story: 'S-0921', namespace: 's-0921' };
		send({ method: 'kluster', params: { ...deploy, step: 'started' } });
		send({ method: 'kluster', params: { ...deploy, step: 'build' } });
		send({ method: 'kluster', params: { ...deploy, step: 'ended', outcome: 'failed' } });
		send({
			method: 'kluster',
			params: { project: 'harbour', kind: 'promote', story: '', namespace: 'flow', step: 'started' }
		});
		send({ method: 'checks', params: { project: 'harbour', story: 'S-0921', step: 'started' } });
		send({ method: 'checks', params: { project: 'harbour', story: 'S-0921', step: 'unit' } });
		send({
			method: 'checks',
			params: { project: 'harbour', story: 'S-0921', step: 'ended', outcome: 'passed' }
		});
		// no kind, not a story, and not a notification: none is announced
		send({ method: 'kluster', params: { project: 'harbour', story: 'S-0921', step: 'build' } });
		send({ method: 'checks', params: { project: 'harbour', story: 7, step: 'unit' } });
		send({ id: 96, method: 'kluster', params: { ...deploy, step: 'load' } });
		send({ id: 97, method: 'checks', params: { story: 'S-1', step: 'unit' } });
		await handled(flai);
		expect(heard).toEqual([
			'kluster S-0921 deploy started',
			'kluster S-0921 deploy build',
			'kluster S-0921 deploy ended',
			'kluster  promote started',
			'checks S-0921 started',
			'checks S-0921 unit',
			'checks S-0921 ended'
		]);
		expect(projects).toEqual([
			'harbour kluster S-0921 deploy started',
			'harbour kluster S-0921 deploy build',
			'harbour kluster S-0921 deploy ended',
			'harbour kluster  promote started',
			'harbour checks S-0921 started',
			'harbour checks S-0921 unit',
			'harbour checks S-0921 ended'
		]);
	});

	// ADR-0402 § 5: a write's run record begins and ends outside the project's files.
	it("passes on flai serve's word that a write's run record began or ended, by its project, and drops what it cannot read", async () => {
		const { registry, hub, url } = await setup();
		const heard: string[] = [];
		hub.on('run', (requestId: string, state: string) => heard.push(`${requestId} ${state}`));
		const projects: string[] = [];
		registry.on('run', (key: string, requestId: string, state: string) =>
			projects.push(`${key} ${requestId} ${state}`)
		);
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		const send = (m: object) => flai.ws.send(JSON.stringify({ jsonrpc: '2.0', ...m }));
		const id = '0b7c4a52-5d7e-4c1f-9a0e-3f1d2c4b5a69';
		send({ method: 'run', params: { project: 'harbour', request_id: id, state: 'running' } });
		send({ method: 'run', params: { project: 'harbour', request_id: id, state: 'ended' } });
		// no request ID, a state flai does not send, and not a notification: none is announced
		send({ method: 'run', params: { project: 'harbour', request_id: '', state: 'ended' } });
		send({ method: 'run', params: { project: 'harbour', request_id: 7, state: 'ended' } });
		send({ method: 'run', params: { project: 'harbour', request_id: id, state: 'done' } });
		send({ id: 98, method: 'run', params: { request_id: id, state: 'ended' } });
		await handled(flai);
		expect(heard).toEqual([`${id} running`, `${id} ended`]);
		expect(projects).toEqual([`harbour ${id} running`, `harbour ${id} ended`]);
	});

	// ADR-0374 §3: an assistant turn starts, writes, and ends outside the project's files.
	it("passes on flai serve's word that an assistant turn moved, by its project, and drops what it cannot read", async () => {
		const { registry, hub, url } = await setup();
		const heard: unknown[][] = [];
		hub.on('assistant', (...args: unknown[]) => heard.push(args));
		const projects: unknown[][] = [];
		registry.on('assistant', (...args: unknown[]) => projects.push(args));
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		const send = (m: object) => flai.ws.send(JSON.stringify({ jsonrpc: '2.0', ...m }));
		const turn = { project: 'harbour', conversation: 'c-1' };
		send({ method: 'assistant', params: { ...turn, step: 'started' } });
		send({ method: 'assistant', params: { ...turn, step: 'text', text: 'Hello' } });
		send({ method: 'assistant', params: { ...turn, step: 'text', text: 'Hello, operator' } });
		send({ method: 'assistant', params: { ...turn, step: 'ended' } });
		// no conversation, a step that is none of the three, text that is not a string, and not a
		// notification: none is announced
		send({ method: 'assistant', params: { project: 'harbour', step: 'started' } });
		send({ method: 'assistant', params: { ...turn, conversation: '', step: 'started' } });
		send({ method: 'assistant', params: { ...turn, conversation: 7, step: 'started' } });
		send({ method: 'assistant', params: { ...turn, step: 'paused' } });
		send({ method: 'assistant', params: { ...turn, step: 'text', text: 42 } });
		send({ id: 95, method: 'assistant', params: { ...turn, step: 'ended' } });
		await handled(flai);
		expect(heard).toEqual([
			['c-1', 'started', undefined],
			['c-1', 'text', 'Hello'],
			['c-1', 'text', 'Hello, operator'],
			['c-1', 'ended', undefined]
		]);
		expect(projects).toEqual(heard.map((args) => ['harbour', ...args]));
	});

	// ADR-0398: a template upgrade session changes outside what the dashboard asked for too.
	it("passes on flai serve's word that the template upgrade session changed, by its project, and drops what it cannot read", async () => {
		const { registry, hub, url } = await setup();
		const heard: unknown[][] = [];
		hub.on('upgrade', (...args: unknown[]) => heard.push(args));
		const projects: unknown[][] = [];
		registry.on('upgrade', (...args: unknown[]) => projects.push(args));
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		const send = (m: object) => flai.ws.send(JSON.stringify({ jsonrpc: '2.0', ...m }));
		const session = { project: 'harbour', to: '2.0.0' };
		send({ method: 'upgrade', params: { ...session, step: 'started' } });
		send({ method: 'upgrade', params: { ...session, step: 'file', path: 'a.txt' } });
		send({
			method: 'upgrade',
			params: { ...session, step: 'status', path: 'a.txt', status: 'approved' }
		});
		send({
			method: 'upgrade',
			params: { ...session, step: 'block', path: 'b.txt', block: 2, decision: 'merged' }
		});
		send({ method: 'upgrade', params: { ...session, step: 'finished' } });
		// no version, a step that is none of the six, a path or a block of the wrong type, and not a
		// notification: none is announced
		send({ method: 'upgrade', params: { project: 'harbour', step: 'started' } });
		send({ method: 'upgrade', params: { ...session, step: 'paused' } });
		send({ method: 'upgrade', params: { ...session, step: 'file', path: 7 } });
		send({
			method: 'upgrade',
			params: { ...session, step: 'block', path: 'b.txt', block: '2' }
		});
		send({ id: 96, method: 'upgrade', params: { ...session, step: 'abandoned' } });
		await handled(flai);
		expect(heard).toEqual([
			[{ to: '2.0.0', step: 'started' }],
			[{ to: '2.0.0', step: 'file', path: 'a.txt' }],
			[{ to: '2.0.0', step: 'status', path: 'a.txt', status: 'approved' }],
			[{ to: '2.0.0', step: 'block', path: 'b.txt', block: 2, decision: 'merged' }],
			[{ to: '2.0.0', step: 'finished' }]
		]);
		expect(projects).toEqual(heard.map((args) => ['harbour', ...args]));
	});

	// S-1028, ADR-0400: a story's rebase merge is told by the same notification, with its story and no version
	it("passes on flai serve's word that a story's rebase merge changed, with its story", async () => {
		const { registry, hub, url } = await setup();
		const heard: unknown[][] = [];
		hub.on('upgrade', (...args: unknown[]) => heard.push(args));
		const projects: unknown[][] = [];
		registry.on('upgrade', (...args: unknown[]) => projects.push(args));
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		const send = (m: object) => flai.ws.send(JSON.stringify({ jsonrpc: '2.0', ...m }));
		const merge = { project: 'harbour', story: 'S-0042' };
		send({ method: 'upgrade', params: { ...merge, step: 'started' } });
		send({
			method: 'upgrade',
			params: { ...merge, step: 'block', path: 'a.go', block: 1, decision: 'open' }
		});
		send({ method: 'upgrade', params: { ...merge, step: 'said', path: 'a.go', block: 1 } });
		// an empty story names nothing, and a story of the wrong type is none: neither is announced
		send({ method: 'upgrade', params: { project: 'harbour', story: '', step: 'started' } });
		send({ method: 'upgrade', params: { project: 'harbour', story: 42, step: 'started' } });
		send({ method: 'upgrade', params: { ...merge, step: 'finished' } });
		await handled(flai);
		expect(heard).toEqual([
			[{ story: 'S-0042', step: 'started' }],
			[{ story: 'S-0042', step: 'block', path: 'a.go', block: 1, decision: 'open' }],
			[{ story: 'S-0042', step: 'said', path: 'a.go', block: 1 }],
			[{ story: 'S-0042', step: 'finished' }]
		]);
		expect(projects).toEqual(heard.map((args) => ['harbour', ...args]));
	});

	// ADR-0422: the table is kept in name order, so that a method two stories add goes on two lines
	it('keeps METHODS in name order, each release three numbers', () => {
		expect(tableFaults(METHODS)).toEqual([]);
		expect(REQUIRED_METHODS).toEqual(Object.keys(METHODS));
	});

	it('names the method whose row is out of order or whose release is not three numbers', () => {
		expect(tableFaults({ 'item.get': '', 'item.new': '1.2.3', 'items.list': '' })).toEqual([]);
		expect(tableFaults({ 'item.new': '', 'main.stash': '1.2.3', 'item.get': '' })).toEqual([
			'item.get is out of order: it goes before main.stash'
		]);
		for (const release of ['1.136', '1.136.3.1', 'v1.136.3', '1.136.x', 'next'])
			expect(tableFaults({ 'item.get': '', 'item.new': release })).toEqual([
				`item.new has the release "${release}", which is not three numbers`
			]);
	});

	it('gives the newest release among those of the methods missing, compared as numbers', () => {
		const table = {
			'a.last': '1.136.10',
			'b.first': '1.122.0',
			'c.older': '1.136.9',
			'd.minor': '1.99.12',
			'e.none': '',
			'f.none': ''
		};
		expect(releaseBringing(['b.first', 'c.older', 'd.minor'], table)).toBe('1.136.9');
		expect(releaseBringing(['a.last', 'c.older'], table)).toBe('1.136.10');
		expect(releaseBringing(['c.older', 'a.last'], table)).toBe('1.136.10');
		// a method with no release is older than every method with one, whose release brings it too
		expect(releaseBringing(['b.first', 'e.none'], table)).toBe('1.122.0');
		expect(releaseBringing(['e.none', 'f.none'], table)).toBeUndefined();
		expect(releaseBringing([], table)).toBeUndefined();
	});

	// S-0954: a flai older than the assistant's methods is told which release brings them
	it('names the release that brings the methods a flai lacks, when it knows it', () => {
		const assistant = REQUIRED_METHODS.filter((m) => m.startsWith('assistant.'));
		expect(assistant).toEqual([
			'assistant.delete',
			'assistant.get',
			'assistant.list',
			'assistant.read',
			'assistant.send'
		]);
		expect(releaseBringing(assistant)).toBe('1.122.0');
		// S-1038: the words name what the flai cannot do and the release that can, and no shell command
		expect(tooOld('1.121.0', assistant)).toBe(
			'flai 1.121.0 cannot show this project yet (it lacks 5 of the methods this dashboard asks for: assistant.delete, assistant.get, assistant.list, …); flai 1.122.0 or newer can.'
		);
		expect(tooOld('1.7.0', ['checks.run', 'checks.cancel'])).toBe(
			'flai 1.7.0 cannot show this project yet (it lacks 2 of the methods this dashboard asks for: checks.run, checks.cancel).'
		);
		for (const words of [tooOld('1.121.0', assistant), tooOld('', ['checks.run'])])
			expect(words).not.toMatch(/self-upgrade|upgrade flai on the host|flai serve stop/);
	});

	// S-1038: the same as data, for the host banner's Upgrade flai button
	it('gives what a flai that lacks methods cannot do as a need', () => {
		const assistant = REQUIRED_METHODS.filter((m) => m.startsWith('assistant.'));
		expect(tooOldNeed('1.121.0', assistant)).toEqual({
			what: 'show this project',
			method: 'assistant.delete',
			release: '1.122.0',
			flai: '1.121.0'
		});
		// no release METHODS gives, and no version the flai gave
		expect(tooOldNeed('', ['checks.run', 'checks.cancel'])).toEqual({
			what: 'show this project',
			method: 'checks.run'
		});
		expect(tooOld(undefined, ['checks.run'])).toBe(
			'This flai cannot show this project yet (it lacks 1 of the methods this dashboard asks for: checks.run).'
		);
	});

	it('answers a flai without the assistant methods as too old, naming flai 1.122.0', async () => {
		const { hub, url } = await setup();
		const old = await connect(
			url,
			KEY,
			undefined,
			{},
			REQUIRED_METHODS.filter((m) => !m.startsWith('assistant.')),
			undefined,
			{ flai: '1.121.0' }
		);
		cleanup.push(() => old.ws.terminate());
		const status = hub.status();
		expect(status.missing).toEqual([
			'assistant.delete',
			'assistant.get',
			'assistant.list',
			'assistant.read',
			'assistant.send'
		]);
		expect(tooOld(status.flai, status.missing ?? [])).toContain(
			'lacks 5 of the methods this dashboard asks for: assistant.delete, assistant.get, assistant.list, …); flai 1.122.0 or newer can.'
		);
		expect(tooOldNeed(status.flai, status.missing ?? []).release).toBe('1.122.0');
	});

	it('says what a flai older than the dashboard does not offer', async () => {
		const { hub, url } = await setup();
		const old = await connect(url, KEY, undefined, {}, ['project.info', 'board.get']);
		cleanup.push(() => old.ws.terminate());
		const missing = hub.status().missing ?? [];
		expect(missing).toContain('accept.run');
		expect(missing).not.toContain('board.get');
		old.ws.terminate();
		await gone(hub);
		const current = await connect(url, KEY);
		cleanup.push(() => current.ws.terminate());
		expect(hub.status().missing).toEqual([]);
	});

	// ADR-0402 § 1: the actions route runs only a method the connected flai offers
	it('keeps every method the connected flai offered, off its status, and none once it is gone', async () => {
		const { hub, url } = await setup();
		expect(hub.offered()).toBeNull();
		const offered = [...REQUIRED_METHODS, 'later.method'];
		const flai = await connect(url, KEY, undefined, {}, offered);
		cleanup.push(() => flai.ws.terminate());
		expect(hub.offered()).toEqual(offered);
		expect(hub.status()).not.toHaveProperty('methods');
		flai.ws.terminate();
		await eventually(() => expect(hub.offered()).toBeNull());
	});

	it('names flai 1.136.0 as the release that brings run.status (S-1031)', () => {
		expect(REQUIRED_METHODS).toContain('run.status');
		expect(releaseBringing(['run.status'])).toBe('1.136.0');
	});

	it('hands a request its progress, by the request ID', async () => {
		const { hub, url } = await setup();
		const flai = await connect(url, KEY, () => undefined);
		cleanup.push(() => flai.ws.terminate());
		flai.ws.on('message', (data) => {
			const m = JSON.parse(data.toString());
			if (m.method !== 'accept.run') return;
			for (const step of ['merged', 'committed'])
				flai.ws.send(
					JSON.stringify({
						jsonrpc: '2.0',
						method: '$/progress',
						params: { id: m.id, value: step }
					})
				);
			// progress for a request that is not waiting is dropped
			flai.ws.send(
				JSON.stringify({ jsonrpc: '2.0', method: '$/progress', params: { id: 9999, value: 'x' } })
			);
			flai.ws.send(JSON.stringify({ jsonrpc: '2.0', id: m.id, result: { data: 'done' } }));
		});
		const steps: unknown[] = [];
		await expect(hub.ask('accept.run', {}, 2000, (v) => steps.push(v))).resolves.toEqual({
			data: 'done'
		});
		expect(steps).toEqual(['merged', 'committed']);
	});

	it('keeps what flai sent with an error', async () => {
		const { hub, url } = await setup();
		const flai = await connect(url, KEY, () => undefined);
		cleanup.push(() => flai.ws.terminate());
		flai.ws.on('message', (data) => {
			const m = JSON.parse(data.toString());
			if (m.id)
				flai.ws.send(
					JSON.stringify({
						jsonrpc: '2.0',
						id: m.id,
						error: { code: -32009, message: 'the file changed', data: { hash: 'h2' } }
					})
				);
		});
		await expect(hub.ask('doc.save')).rejects.toMatchObject({ code: -32009, data: { hash: 'h2' } });
	});

	// S-0080: one dashboard, several projects, one shared credential.
	it('serves two projects over two connections at once, without either replacing the other', async () => {
		const { registry, url } = await setup();
		const first = await connect(url, KEY, () => ({ from: 'harbour' }), {}, REQUIRED_METHODS, {
			key: 'harbour',
			name: 'Harbour'
		});
		const second = await connect(url, KEY, () => ({ from: 'quay' }), {}, REQUIRED_METHODS, {
			key: 'quay',
			name: 'Quay'
		});
		cleanup.push(() => {
			first.ws.terminate();
			second.ws.terminate();
		});
		await Promise.all([handled(first), handled(second)]);
		expect(first.ws.readyState).toBe(WebSocket.OPEN);
		expect(registry.hub('harbour').status()).toMatchObject({
			connected: true,
			serves: { key: 'harbour' }
		});
		expect(registry.hub('quay').status()).toMatchObject({
			connected: true,
			serves: { key: 'quay' }
		});
		await expect(registry.hub('harbour').ask('project.info')).resolves.toEqual({ from: 'harbour' });
		await expect(registry.hub('quay').ask('project.info')).resolves.toEqual({ from: 'quay' });

		// losing one project's connection does not touch the other's
		first.ws.terminate();
		await gone(registry.hub('harbour'));
		expect(registry.hub('quay').status().connected).toBe(true);

		expect(registry.list().map((p) => p.key)).toEqual(['harbour', 'quay']);
	});

	it('tells a project nothing has ever connected for apart from one that merely is not connected now', async () => {
		const { registry } = await setup();
		expect(registry.peek('harbour')).toBeDefined(); // set() in the test's own setup()
		expect(registry.peek('never-seen')).toBeUndefined();
	});

	it('solo() is the one connected project when there is exactly one, so a caller naming none keeps working', async () => {
		const { registry, hub, url } = await setup();
		expect(registry.solo()).toBe(hub); // vivified by the test's own setup(), before any connection
		expect(registry.solo().status()).toEqual({ configured: true, connected: false });

		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		expect(registry.solo()).toBe(hub);
		expect(registry.solo().status().connected).toBe(true);

		// a second project appears: naming none is now ambiguous, not silently the first project
		const second = await connect(url, KEY, undefined, {}, REQUIRED_METHODS, {
			key: 'quay',
			name: 'Quay'
		});
		cleanup.push(() => second.ws.terminate());
		expect(registry.solo()).not.toBe(hub);
		expect(registry.solo().status()).toEqual({ configured: true, connected: false });
		// each project on its own is still reachable by name
		expect(registry.hub('harbour').status().connected).toBe(true);
		expect(registry.hub('quay').status().connected).toBe(true);
	});

	// S-0098: a repository offered for import connects as a candidate. It answers only the import
	// methods by design, so nothing counts as missing; it is listed while connected and not after
	// (it was imported, or its folder is no longer named); and it is never "the one project".
	it('adopts a candidate as a repository offered for import', async () => {
		const { registry, url } = await setup();
		const project = await connect(url, KEY, () => ({ name: 'Harbour' }));
		cleanup.push(() => project.ws.terminate());
		const offered = await connect(
			url,
			KEY,
			() => ({ tests: [] }),
			{},
			['import.preview', 'import.run'],
			{ key: 'import-widget', name: 'widget' },
			{ kind: 'candidate' }
		);
		expect(registry.peek('import-widget')?.status()).toMatchObject({
			connected: true,
			candidate: true,
			missing: []
		});
		expect(registry.list()).toEqual([
			expect.objectContaining({ key: 'harbour', connected: true }),
			expect.objectContaining({ key: 'import-widget', candidate: true, connected: true })
		]);
		expect(registry.list()[0].candidate).toBeUndefined();
		// one project and a candidate: a request with no ?project= still means the project
		expect(registry.solo()).toBe(registry.peek('harbour'));

		offered.ws.terminate();
		await offered.closed;
		await eventually(() => expect(registry.list().map((p) => p.key)).toEqual(['harbour']));
	});

	// S-0121: flai serve says `removed` before it drops a project that left its registry. The
	// project leaves the list once its connection closes, while one that only lost its flai (a
	// restart) stays; a new connection for the key brings it back.
	it('drops a project its flai said was removed, and takes it back when it connects again', async () => {
		const { registry, url } = await setup();
		const harbour = await connect(url, KEY);
		cleanup.push(() => harbour.ws.terminate());
		const quay = await connect(url, KEY, () => ({ name: 'Quay' }), {}, REQUIRED_METHODS, {
			key: 'quay',
			name: 'Quay'
		});
		quay.ws.send(
			JSON.stringify({ jsonrpc: '2.0', method: 'removed', params: { project: 'quay' } })
		);
		quay.ws.close();
		await quay.closed;
		harbour.ws.terminate();
		await harbour.closed;
		await eventually(() =>
			expect(registry.list()).toEqual([
				expect.objectContaining({ key: 'harbour', connected: false })
			])
		);
		expect(registry.solo()).toBe(registry.peek('harbour'));

		const back = await connect(url, KEY, () => ({ name: 'Quay' }), {}, REQUIRED_METHODS, {
			key: 'quay',
			name: 'Quay'
		});
		cleanup.push(() => back.ws.terminate());
		expect(registry.list().map((p) => p.key)).toEqual(['harbour', 'quay']);
	});

	// S-0237: flai's release stamp is judged before the credential, and the dashboard answers with its own.
	it('answers a signed flai with its own stamp, adopts it, and marks it signed', async () => {
		const { registry, hub, url } = await setup();
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		expect(PROTOCOL).toBe(2);
		expect(flai.hello).toMatchObject({ release: DASHBOARD });
		expect(hub.status()).toMatchObject({ connected: true, signed: true });
		expect(hub.status().refused).toBeUndefined();
		expect(registry.list()).toEqual([
			expect.objectContaining({ key: 'harbour', connected: true, signed: true })
		]);
	});

	it('answers without a stamp when it has none, as a development build', async () => {
		const { url } = await setup({ stamp: null });
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		expect(flai.hello).toHaveProperty('nonce');
		expect(flai.hello).not.toHaveProperty('release');
	});

	it('closes an unsigned flai with 4403 before the proof, and keeps the refusal against its project', async () => {
		const { registry, url } = await setup();
		const cases: { params: Record<string, unknown>; reason: string; flai: string }[] = [
			{ params: {}, reason: 'missing stamp', flai: '9.9.9' },
			// a flai from before the stamp: protocol 1, no field, refused as unsigned, not as malformed
			{ params: { protocol: 1, flai: '1.40.0' }, reason: 'missing stamp', flai: '1.40.0' },
			{
				params: { release: { statement: '', signature: '' } },
				reason: 'missing stamp',
				flai: '9.9.9'
			},
			{ params: { release: DASHBOARD }, reason: 'wrong component flaiover', flai: '9.9.9' },
			{
				params: { release: stamp('flai 9.9.8 abc1234', other.privateKey) },
				reason: 'invalid signature',
				flai: '9.9.8'
			},
			{
				params: { release: { statement: 'flai 9.9.9', signature: SIGNED.signature } },
				reason: 'invalid signature',
				flai: '9.9.9'
			}
		];
		for (const c of cases) {
			const refused = await sayHello(url, c.params);
			// closed with nothing sent: no nonce to prove against, and no proof of the dashboard's
			expect(refused, c.reason).toEqual({
				code: CLOSE_UNSIGNED,
				reason: `unsigned peer: ${c.reason}`,
				messages: []
			});
			const kept = registry.peek('harbour')?.status().refused;
			expect(kept, c.reason).toMatchObject({ reason: c.reason, flai: c.flai });
			expect(new Date(kept!.at).toISOString()).toBe(kept!.at);
		}
		expect(CLOSE_UNSIGNED).toBe(4403);
		const [row] = registry.list();
		expect(row).toMatchObject({
			key: 'harbour',
			connected: false,
			refused: { reason: 'invalid signature', flai: '9.9.9' }
		});
		expect(row.signed).toBeUndefined();
	});

	it('forgets the refusal once a signed flai for the project is adopted', async () => {
		const { hub, url } = await setup();
		await sayHello(url, {});
		expect(hub.status()).toMatchObject({ connected: false, refused: { reason: 'missing stamp' } });
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		expect(hub.status()).toMatchObject({ connected: true, signed: true });
		expect(hub.status().refused).toBeUndefined();
	});

	it('serves an unsigned flai, an older one too, marked unsigned, when told to allow it', async () => {
		const { hub, url } = await setup({ allowUnsigned: true });
		const flai = await connect(url, KEY, undefined, {}, REQUIRED_METHODS, undefined, {
			protocol: 1,
			release: undefined
		});
		cleanup.push(() => flai.ws.terminate());
		expect(hub.status()).toMatchObject({ connected: true, signed: false, unsigned: ['flai'] });
		expect(hub.status().refused).toBeUndefined();
	});

	it('refuses a stamp that does not verify or names another component even when told to allow unsigned', async () => {
		const { url } = await setup({ allowUnsigned: true });
		for (const release of [stamp('flai 9.9.9 abc1234', other.privateKey), DASHBOARD]) {
			const refused = await sayHello(url, { release });
			expect(refused.code, release.statement).toBe(CLOSE_UNSIGNED);
		}
	});

	it('still refuses a protocol it does not speak as a protocol, not as unsigned', async () => {
		const { url } = await setup();
		const refused = await sayHello(url, { protocol: 3, release: SIGNED });
		expect(refused).toMatchObject({ code: 4400, reason: 'protocol' });
		expect(refused.messages).toEqual([
			expect.objectContaining({
				error: expect.objectContaining({ message: 'this dashboard speaks protocol 2, flai sent 3' })
			})
		]);
	});

	it('makes a project known by its refusal alone, without making a proven one ambiguous', async () => {
		const { registry, url } = await setup(); // harbour, named here, is the one project
		await sayHello(url, { project: { key: 'quay', name: 'Quay' } });
		expect(registry.peek('quay')?.status()).toMatchObject({
			connected: false,
			refused: { reason: 'missing stamp' }
		});
		expect(registry.list().map((p) => p.key)).toEqual(['harbour', 'quay']);
		expect(registry.solo()).toBe(registry.peek('harbour'));
	});

	it('is the one project when a refusal is all it knows, and keeps at most eight such', async () => {
		const registry = new AgentRegistry(KEY, { peerKeys: [release.pem] });
		const s = await serve(registry);
		cleanup.push(() => {
			registry.close();
			s.server.close();
		});
		await sayHello(s.url, { project: { key: 'p0', name: '' } });
		expect(registry.solo()).toBe(registry.peek('p0'));
		expect(registry.solo().status().refused?.reason).toBe('missing stamp');
		for (let i = 1; i < 10; i++) await sayHello(s.url, { project: { key: `p${i}`, name: '' } });
		expect(registry.list()).toHaveLength(8);
		expect(registry.peek('p9')).toBeUndefined();
		expect(registry.solo().status()).toEqual({ configured: true, connected: false });
	});
});

// S-0239: the process registry reads FLAIOVER_ALLOW_UNSIGNED, which flai dashboard gives a container
// it starts as a development build, and each connection records which side it let through unsigned.
describe('the registry under FLAIOVER_ALLOW_UNSIGNED', () => {
	const cleanup: (() => void)[] = [];
	afterEach(() => {
		for (const f of cleanup.splice(0)) f();
		vi.restoreAllMocks();
	});

	const keyFile = join(mkdtempSync(join(tmpdir(), 'flaiover-agent-')), 'agent-key');
	writeFileSync(keyFile, KEY);

	/** The process registry, made from env as the server makes it, on a real HTTP server. */
	async function start(allow: string | undefined, opt: RegistryOptions = {}) {
		resetAgent();
		const env = { FLAIOVER_AGENT_KEY_FILE: keyFile, FLAIOVER_ALLOW_UNSIGNED: allow };
		const registry = processRegistry(env, { peerKeys: [release.pem], stamp: DASHBOARD, ...opt });
		const s = await serve(registry);
		cleanup.push(() => {
			resetAgent();
			s.server.close();
		});
		return { registry, hub: registry.hub('harbour'), ...s };
	}

	/** Whether a call to warn is the one that says a connection was let through unsigned. */
	const warnsUnsigned = ([fields]: unknown[]) =>
		typeof fields === 'object' && fields !== null && 'unsigned' in fields;

	/** A flai with no stamp, as scripts/flai.sh builds one, that completes the handshake. */
	async function unstamped(url: string, key = KEY) {
		const flai = await connect(url, key, undefined, {}, REQUIRED_METHODS, undefined, {
			release: undefined
		});
		cleanup.push(() => flai.ws.terminate());
		return flai;
	}

	it('closes a flai with no stamp with 4403 when the variable is unset or anything but 1', async () => {
		for (const allow of [undefined, '', '0', 'true']) {
			const { hub, url } = await start(allow);
			const refused = await sayHello(url, {});
			expect(refused, String(allow)).toMatchObject({
				code: CLOSE_UNSIGNED,
				reason: 'unsigned peer: missing stamp'
			});
			expect(hub.status().connected, String(allow)).toBe(false);
			for (const f of cleanup.splice(0)) f();
		}
	});

	it('serves a flai with no stamp when it is 1, recorded as the unsigned side flai, and warns once', async () => {
		const warn = vi.spyOn(log(), 'warn');
		const { registry, hub, url } = await start('1');
		await unstamped(url);
		expect(hub.status()).toMatchObject({ connected: true, signed: false, unsigned: ['flai'] });
		expect(registry.list()).toEqual([
			expect.objectContaining({
				key: 'harbour',
				connected: true,
				signed: false,
				unsigned: ['flai']
			})
		]);
		expect(warn.mock.calls.filter(warnsUnsigned)).toEqual([
			[
				{ component: 'agent', project: 'harbour', flai: '9.9.9', unsigned: ['flai'] },
				expect.any(String)
			]
		]);
	});

	it('forgets which side was unsigned once the flai disconnects', async () => {
		const { registry, hub, url } = await start('1');
		const flai = await unstamped(url);
		flai.ws.terminate();
		await flai.closed;
		await gone(hub);
		expect(hub.status().unsigned).toBeUndefined();
		expect(registry.list()[0].unsigned).toBeUndefined();
	});

	it('still refuses a bad signature or another component when it is 1', async () => {
		const { url } = await start('1');
		for (const stamped of [stamp('flai 9.9.9 abc1234', other.privateKey), DASHBOARD]) {
			const refused = await sayHello(url, { release: stamped });
			expect(refused.code, stamped.statement).toBe(CLOSE_UNSIGNED);
		}
	});

	it('still refuses the wrong credential when it is 1, signed or not', async () => {
		const { hub, url } = await start('1');
		const withoutStamp = await unstamped(url, 'some-other-key');
		expect(await withoutStamp.closed).toBe(4401);
		const signed = await connect(url, 'some-other-key');
		expect(await signed.closed).toBe(4401);
		expect(hub.status().connected).toBe(false);
	});

	it('records the dashboard as unsigned when this build has no stamp of its own, beside flai when both are', async () => {
		const { hub, url } = await start('1', { stamp: null });
		const signed = await connect(url, KEY);
		cleanup.push(() => signed.ws.terminate());
		expect(hub.status()).toMatchObject({ connected: true, signed: true, unsigned: ['dashboard'] });
		signed.ws.terminate();
		await signed.closed;
		await gone(hub);
		await unstamped(url);
		expect(hub.status()).toMatchObject({
			connected: true,
			signed: false,
			unsigned: ['flai', 'dashboard']
		});
	});

	it('records the dashboard as unsigned with the variable unset when this build has no stamp, and warns once', async () => {
		const warn = vi.spyOn(log(), 'warn');
		const { registry, hub, url } = await start(undefined, { stamp: null });
		const signed = await connect(url, KEY);
		cleanup.push(() => signed.ws.terminate());
		expect(hub.status()).toMatchObject({ connected: true, signed: true, unsigned: ['dashboard'] });
		expect(registry.list()[0].unsigned).toEqual(['dashboard']);
		expect(warn.mock.calls.filter(warnsUnsigned)).toEqual([
			[
				expect.objectContaining({
					component: 'agent',
					project: 'harbour',
					unsigned: ['dashboard']
				}),
				expect.any(String)
			]
		]);
	});

	it('records nothing for a signed pair when it is 1, and warns nothing', async () => {
		const warn = vi.spyOn(log(), 'warn');
		const { registry, hub, url } = await start('1');
		const flai = await connect(url, KEY);
		cleanup.push(() => flai.ws.terminate());
		expect(hub.status()).toMatchObject({ connected: true, signed: true });
		expect(hub.status().unsigned).toBeUndefined();
		expect(registry.list()[0].unsigned).toBeUndefined();
		expect(warn.mock.calls.filter(warnsUnsigned)).toEqual([]);
	});

	it('lets an explicit option win over the variable', async () => {
		const { url } = await start('1', { allowUnsigned: false });
		expect((await sayHello(url, {})).code).toBe(CLOSE_UNSIGNED);
	});
});

// S-0534: the providers flai serve holds every agent start on, read from agent.status's state.budget.
describe('heldBudget', () => {
	const hold = {
		provider: 'claude-code',
		limit: 'usage_limit_reached',
		status: 429,
		since: '2026-10-28T05:30:00Z',
		until: '2026-10-28T09:00:00Z'
	};
	const hub = (answer: () => Promise<unknown>) => ({ ask: vi.fn(answer) as AgentHub['ask'] });
	const answering = (status: unknown) => hub(async () => status);

	it('asks agent.status and returns its budget', async () => {
		const h = answering({ enabled: true, state: { command: 'claude', budget: [hold] } });
		expect(await heldBudget(h, 1500)).toEqual([hold]);
		expect(h.ask).toHaveBeenCalledWith('agent.status', {}, 1500);
	});

	it('returns none while agent.status holds none', async () => {
		const answers = [
			{ enabled: false },
			{ enabled: true, state: { command: 'claude' } },
			{ enabled: true, state: { budget: null } },
			{ enabled: true, state: { budget: [] } }
		];
		for (const answer of answers) expect(await heldBudget(answering(answer), 1500)).toBeUndefined();
	});

	it('returns none when flai does not answer', async () => {
		const h = hub(async () => {
			throw new AgentError(504, 'the host flai did not answer agent.status in time');
		});
		expect(await heldBudget(h, 1500)).toBeUndefined();
	});
});
