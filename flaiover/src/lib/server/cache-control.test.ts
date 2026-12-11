import { describe, expect, it } from 'vitest';
import { revalidateHtml } from './cache-control';

function answer(type: string, cacheControl?: string): Response {
	return new Response('x', {
		headers: { 'content-type': type, ...(cacheControl ? { 'cache-control': cacheControl } : {}) }
	});
}

describe('revalidateHtml (S-0942)', () => {
	it.each(['text/html', 'text/html; charset=utf-8'])('makes %s no-cache', (type) => {
		const page = answer(type);
		expect(revalidateHtml(page)).toBe(page);
		expect(page.headers.get('cache-control')).toBe('no-cache');
	});

	it.each(['application/json', 'application/x-ndjson', 'image/png'])('leaves %s alone', (type) => {
		expect(revalidateHtml(answer(type)).headers.get('cache-control')).toBeNull();
	});

	it('keeps what a route set itself', () => {
		for (const type of ['text/html', 'application/x-ndjson'])
			expect(revalidateHtml(answer(type, 'no-store')).headers.get('cache-control')).toBe(
				'no-store'
			);
	});
});
