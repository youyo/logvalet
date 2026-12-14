import { execFile } from 'node:child_process';
import { once } from 'node:events';
import { mkdtemp, rm } from 'node:fs/promises';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { promisify } from 'node:util';
import { expect, test } from 'e2e';

const run = promisify(execFile);

function comment(id: number, key: number) {
  return {
    id, type: 3, created: '2026-01-01T00:00:00Z',
    content: { id: key + 1000, key_id: key, summary: 'Fixture', comment: { id, content: 'Hello' } },
  };
}

test('activity changes: checkpoint, retry, deduplication and project scope', async () => {
  const events = [comment(100, 1)];
  let fail = false;
  const requests: URL[] = [];
  const backlog = createServer((req, res) => {
    const url = new URL(req.url!, 'http://127.0.0.1');
    requests.push(url);
    if (req.method !== 'GET' || url.pathname !== '/api/v2/projects/OPS/activities') {
      res.writeHead(404).end();
      return;
    }
    res.setHeader('Content-Type', 'application/json');
    if (fail) {
      res.writeHead(403).end(JSON.stringify({ errors: [{ code: 5, message: 'fixture denied' }] }));
      return;
    }
    const q = url.searchParams;
    // Include the cursor boundary to exercise duplicate suppression.
    const rows = events.filter(({ id }) =>
      id >= Number(q.get('minId') ?? 0) && id <= Number(q.get('maxId') ?? Infinity));
    if (q.get('order') !== 'asc') rows.reverse();
    res.end(JSON.stringify(rows.slice(0, Number(q.get('count') ?? 20))));
  });
  const home = await mkdtemp(join(tmpdir(), 'logvalet-changes-'));
  try {
    backlog.listen(0, '127.0.0.1');
    await once(backlog, 'listening');
    const addr = backlog.address();
    if (!addr || typeof addr === 'string') throw new Error('Missing listener');
    const base = 'http://127.0.0.1:' + addr.port;
    const cli = (project: string, ...flags: string[]) => run('./logvalet', [
      'activity', 'changes', '--project', project, '--base-url', base, ...flags,
    ], { env: { HOME: home, LOGVALET_ACCESS_TOKEN: 'fixture' }, timeout: 5000 });
    async function poll(cursor: string, ...flags: string[]) {
      return JSON.parse((await cli('OPS', '--cursor', cursor, ...flags)).stdout);
    }
    async function rejected(project: string, cursor: string) {
      const error = await cli(project, '--cursor', cursor).then(() => null, e => e);
      expect(error?.code > 0).toBe(true);
      const body = JSON.parse(error.stdout);
      expect(Boolean(body.error)).toBe(true);
      expect('next_cursor' in body).toBe(false);
    }

    const init = JSON.parse((await cli('OPS', '--init')).stdout);
    expect(init).toMatchObject({ changes: [], has_more: false });
    expect(typeof init.next_cursor).toBe('string');
    expect(init.next_cursor.length > 0).toBe(true);
    expect(requests[0].searchParams.get('order')).toBe('desc');
    expect(requests[0].searchParams.get('count')).toBe('1');

    await rejected('OTHER', init.next_cursor);
    expect(requests).toHaveLength(1);
    events.push(comment(101, 2), comment(101, 2), comment(103, 2));
    fail = true;
    await rejected('OPS', init.next_cursor);
    fail = false;
    const delta = await poll(init.next_cursor);
    expect(requests.at(-1)!.searchParams.get('minId')).toBe('100');
    expect(requests.at(-1)!.searchParams.get('order')).toBe('asc');
    expect(delta.has_more).toBe(false);
    expect(delta.changes).toHaveLength(1);
    expect(delta.changes[0]).toMatchObject({ issue_key: 'OPS-2', comments: 2 });
    expect(delta.changes[0].activity_ids).toEqual([101, 103]);
    expect(delta.next_cursor === init.next_cursor).toBe(false);
    const empty = await poll(delta.next_cursor);
    expect(empty).toMatchObject({ changes: [], has_more: false, next_cursor: delta.next_cursor });
    expect(requests.at(-1)!.searchParams.get('minId')).toBe('103');

    events.push(comment(104, 3), comment(107, 4));
    const page = await poll(empty.next_cursor, '--limit', '1');
    expect(page.has_more).toBe(true);
    expect(page.changes).toHaveLength(1);
    expect(page.changes[0].activity_ids).toEqual([104]);
    const last = await poll(page.next_cursor, '--limit', '1');
    expect(last.has_more).toBe(false);
    expect(last.changes).toHaveLength(1);
    expect(last.changes[0].activity_ids).toEqual([107]);
  } finally {
    backlog.close();
    await rm(home, { recursive: true, force: true });
  }
});
