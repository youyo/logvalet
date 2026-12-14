import { execFile } from 'node:child_process';
import { once } from 'node:events';
import { mkdtemp, rm } from 'node:fs/promises';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { promisify } from 'node:util';
import { expect, test } from 'e2e';

const run = promisify(execFile);

test('CLI only: removed server commands are not advertised or accepted', async () => {
  const options = { env: {}, timeout: 5000 };
  const { stdout } = await run('./logvalet', ['--help'], options);
  expect(stdout).toContain('user me');
  expect(stdout.toLowerCase().includes('mcp')).toBe(false);
  for (const cmd of ['mcp', 'mcp-stdio']) {
    const error = await run('./logvalet', [cmd, '--help'], options)
      .then(() => null, e => e);
    expect(error?.code > 0).toBe(true);
    expect(error.stderr).toContain('unexpected argument ' + cmd);
  }
});

test('CLI user me: isolate credentials and return the authenticated user as JSON', async () => {
  const calls: string[] = [];
  const backlog = createServer((req, res) => {
    const auth = req.headers.authorization ?? '';
    calls.push(auth);
    if (req.method !== 'GET' || req.url !== '/api/v2/users/myself') {
      res.writeHead(404).end();
      return;
    }
    const name = auth === 'Bearer fixture-a' ? 'Alice' : 'Bob';
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ id: 1, userId: name.toLowerCase(), name }));
  });
  const home = await mkdtemp(join(tmpdir(), 'logvalet-test-'));
  try {
    backlog.listen(0, '127.0.0.1');
    await once(backlog, 'listening');
    const addr = backlog.address();
    if (!addr || typeof addr === 'string') throw new Error('Missing listener');
    const args = ['user', 'me', '--base-url=http://127.0.0.1:' + addr.port];
    const missing = await run('./logvalet', args, { env: { HOME: home }, timeout: 5000 })
      .then(() => null, e => e);
    expect(missing?.code > 0).toBe(true);
    expect(calls).toEqual([]);

    for (const [token, name] of [['fixture-a', 'Alice'], ['fixture-b', 'Bob']]) {
      const { stdout, stderr } = await run('./logvalet', args, {
        env: { HOME: home, LOGVALET_ACCESS_TOKEN: token }, timeout: 5000,
      });
      expect(JSON.parse(stdout)).toMatchObject({ name });
      expect((stdout + stderr).includes(token)).toBe(false);
    }
    expect(calls).toEqual(['Bearer fixture-a', 'Bearer fixture-b']);
  } finally {
    backlog.close();
    await rm(home, { recursive: true, force: true });
  }
});
