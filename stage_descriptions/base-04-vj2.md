In this stage, you'll implement the `initialize` handshake that starts every MCP session.

### The Initialize Handshake

A session is one connection between a client and your server, from launch until stdin closes. Every MCP session starts with a [handshake](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle): a short exchange where the client and server introduce themselves. It's the first thing a client like Claude Desktop or the [MCP Inspector](https://modelcontextprotocol.io/docs/tools/inspector) sends when it connects.

The handshake has three steps:

1. The client sends an `initialize` request.
2. The server answers with an `initialize` result.
3. The client sends a `notifications/initialized` notification to say it's ready.

Here's a real `initialize` request:

```json
{"jsonrpc":"2.0","id":35,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"codecrafters-tester","version":"1.0.0"}}}
```

Notice the `params` field. It holds the request's inputs, like arguments to a function call. Here, the client says which protocol version it wants, which optional features it supports, and its own name and version.

Here's a response your server could send:

```json
{"jsonrpc": "2.0", "id": 35, "result": {"protocolVersion": "2025-11-25", "capabilities": {}, "serverInfo": {"name": "mcp-server", "version": "0.1.0"}}}
```

The `result` has three fields:

- `protocolVersion`: the version of MCP your server will speak.
- `capabilities`: an object that lists the optional features your server supports. For now it's empty, `{}`.
- `serverInfo`: your server's `name` and `version`, both strings. You can pick any values.

### Version Negotiation

MCP versions are named by date. This challenge follows the [2025-11-25](https://modelcontextprotocol.io/specification/2025-11-25) revision. The client asks for a version, and the server answers with the version it will use. The [version negotiation rule](https://modelcontextprotocol.io/specification/2025-11-25/basic/lifecycle#version-negotiation) is:

- If the server supports the requested version, it answers with that same version.
- Otherwise, it answers with a version it does support, usually its latest.

For example, a client that asks for `"1900-01-01"` still gets a result, with `"protocolVersion": "2025-11-25"`. The client then decides whether it can use that version.

For this stage, your server only needs to support `"2025-11-25"`, so it can always answer with it.

### Tests

The tester will execute your program like this:

```bash
$ ./your_program.sh /tmp/<parent>/<folder_name>
```

It will then send an `initialize` request with `"protocolVersion": "2025-11-25"`, like the one above.

Next, it will send `notifications/initialized`, followed by a `ping`, and close stdin.

It will then start your program two more times, each in a new session. The first time it sends `initialize` with `"protocolVersion": "1900-01-01"`, and the second time with `"2025-12-31"` and a string like `"512"` as the request's `id`. MCP has no version with either date.

The tester will verify that:

- All three `initialize` requests get a response with the request's `id`, and a result whose `protocolVersion` is `"2025-11-25"`.
- The result has a `capabilities` object, and a `serverInfo` object with a string `name` and a string `version`.
- `notifications/initialized` gets no response, so the next line is the answer to the `ping`.
- Your server exits with code `0` each time stdin closes.

### Notes

- Some clients only speak an older revision, such as `"2025-06-18"`. If your server supports that revision too, answer with it so they can connect. Otherwise, keep answering with `"2025-11-25"`.
- You'll fill in `capabilities` as your server gains features in later stages.
