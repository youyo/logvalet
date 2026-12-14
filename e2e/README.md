# CLI E2E

From this directory with Node.js 24.8+ and the Go version in ../go.mod:

```sh
npm ci --ignore-scripts
npm test
```

The e2e runner builds the real CLI and checks its help and argument parsing.
It runs user me with an isolated home, first without credentials and then with
two dummy tokens against a loopback Backlog stub. No browser, model, or live
Backlog credentials are needed. The live tests in internal/e2e are separate.

The activity changes test uses a loopback project activity feed. It passes
the opaque cursor between independent CLI processes and checks initialization,
project scoping, retry after failure, duplicate suppression, grouping, empty
polls, and pagination with a lookahead event.
