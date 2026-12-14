# MCP HTTP E2E

From this directory with Node.js 24.8+ and the Go version in ../go.mod:

```sh
npm ci --ignore-scripts
npm test
```

The [e2e API runner](https://e2e.com/docs/api-testing) uses no browser, model,
or credentials. It builds the real CLI, starts it on loopback with an isolated
home and dummy startup key, and exercises /healthz and /mcp with two simulated
users against an ephemeral Backlog stub. The stub checks the actual forwarded
credentials through the request log. This does not run the live Backlog tests
under internal/e2e.
