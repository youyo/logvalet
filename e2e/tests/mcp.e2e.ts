import { spawn } from 'node:child_process';
import { once } from 'node:events';
import { mkdtemp, rm } from 'node:fs/promises';
import { createServer, type Server } from 'node:http';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { setTimeout as delay } from 'node:timers/promises';
import { expect, test } from 'e2e';

async function listen(server: Server) {
  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  const addr = server.address();
  if (!addr || typeof addr === 'string') throw new Error('Missing listener');
  return addr.port;
}

test('MCP HTTP: health, auth boundary and per-request Backlog identity', async ({ request }) => {
  const calls: string[] = [];
  const backlog = createServer((req, res) => {
    calls.push(req.headers.authorization ?? '');
    if (req.method !== 'GET' || req.url !== '/api/v2/users/myself') {
      res.writeHead(404).end();
      return;
    }
    const name = req.headers.authorization === 'Bearer fixture-a' ? 'Alice' : 'Bob';
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ id: 1, userId: name.toLowerCase(), name }));
  });
  const home = await mkdtemp(join(tmpdir(), 'logvalet-test-'));
  try {
    const base = 'http://127.0.0.1:';
    const mockURL = base + await listen(backlog);
    const probe = createServer();
    const port = await listen(probe);
    await new Promise<void>(resolve => probe.close(() => resolve()));
    const url = base + port;
    const child = spawn('./logvalet', [
      'mcp', '--host=127.0.0.1', '--port=' + port, '--base-url=' + mockURL,
    ], { env: { HOME: home, LOGVALET_API_KEY: 'startup-placeholder' }, stdio: 'inherit' });
    const exited = once(child, 'exit');
    try {
      for (let i = 0; i < 100; i++) {
        if (child.exitCode !== null) throw new Error('MCP server stopped');
        if (await fetch(url + '/healthz').then(r => r.ok, () => false)) break;
        await delay(50);
      }
      const health = await request.get(url + '/healthz');
      expect(health.status).toBe(200);
      expect(await health.json()).toEqual({ status: 'ok' });

      const json = { jsonrpc: '2.0', id: 1, method: 'tools/call',
        params: { name: 'logvalet_user_me', arguments: {} } };
      const headers = { Accept: 'application/json, text/event-stream' };
      const denied = await request.post(url + '/mcp', { headers, json });
      expect(denied.status).toBe(401);
      expect(await denied.json()).toMatchObject({ error: { code: 'authentication_error' } });
      expect(calls).toEqual([]);

      for (const [token, name] of [['fixture-a', 'Alice'], ['fixture-b', 'Bob']]) {
        const response = await request.post(url + '/mcp', {
          headers: { ...headers, Authorization: 'Bearer ' + token }, json,
        });
        expect(response.status).toBe(200);
        const rpc = await response.json<{ result: { isError?: boolean; content: { text: string }[] } }>();
        expect(rpc).toMatchObject({ jsonrpc: '2.0', id: 1 });
        expect(rpc.result.isError === true).toBe(false);
        expect(rpc.result.content[0].text).toContain(name);
      }
      expect(calls).toEqual(['Bearer fixture-a', 'Bearer fixture-b']);
    } finally {
      child.kill();
      await exited;
    }
  } finally {
    backlog.close();
    await rm(home, { recursive: true, force: true });
  }
});
