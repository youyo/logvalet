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
